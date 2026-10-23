package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// phpBaseReference selects a syntax root slot rather than a whole member expression spelling.
func phpBaseReference(node *tsitter.Node) *tsitter.Node {
	for node != nil {
		switch node.Type() {
		case "variable_name", "name", "relative_name", "qualified_name":
			return node
		case "member_access_expression", "nullsafe_member_access_expression":
			node = node.ChildByFieldName("object")
		case "parenthesized_expression":
			node = node.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// callTarget supplies one lexical decision to structural and value-flow materialization.
func (context *phpExpressionContext) callTarget(call phpDeferredCall) (basetypes.ToNode, map[string]any) {
	target := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: call.name, Language: basetypes.LanguagePHP, ArgCount: call.argCount}
	meta := map[string]any{basetypes.MetaNamespace: context.namespaceAt(call.node)}
	if call.node == nil {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return target, meta
	}
	site := call.node.ChildByFieldName("function")
	namespace := basetypes.LexicalNamespaceFunction
	if call.isMember {
		site = phpBaseReference(call.node.ChildByFieldName("object"))
		namespace = ""
	}
	if call.isStatic {
		site = call.node.ChildByFieldName("scope")
		namespace = basetypes.LexicalNamespaceType
	}
	if call.isNew {
		site = phpCreationType(call.node)
		namespace = basetypes.LexicalNamespaceType
	}
	name := ""
	if site != nil {
		name = site.Content(context.source)
	}
	if strings.HasPrefix(name, "$") {
		namespace = ""
	} else {
		name = strings.ToLower(name)
	}
	lookup := context.lookup(name, namespace, site)
	meta[basetypes.MetaLexicalName], meta[basetypes.MetaLexicalNamespace], meta[basetypes.MetaLexicalState] = name, namespace, lookup.State
	phpStampDeclaration(meta, lookup.Binding.Declaration)
	if lookup.Binding.Kind == basetypes.LexicalImport {
		meta[basetypes.MetaImportPath], meta[basetypes.MetaImportLocalName] = lookup.Binding.TypeName, lookup.Binding.Name
	}
	if call.isMember || call.isStatic || call.isNew {
		return context.typedCallTarget(call, target, meta)
	}
	if namespace == "" {
		if id := context.closureTarget(lookup); id != "" {
			return basetypes.ToNode{ID: id, IsResolved: true, ArgCount: call.argCount}, meta
		}
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return target, meta
	}
	if strings.Contains(name, "\\") {
		qualified := context.qualifiedFunction(name, site)
		target.Name, target.QualName = qualified, qualified
		meta[basetypes.MetaLookupQualifiedName] = qualified
		return target, meta
	}
	if lookup.State == basetypes.LexicalBound && lookup.Binding.Kind == basetypes.LexicalFunction {
		if id := context.graphDeclaration(lookup.Binding); id != "" {
			return basetypes.ToNode{ID: id, IsResolved: true, ArgCount: call.argCount}, meta
		}
	}
	return target, meta
}

// typedCallTarget keeps member semantics separate from occupancy of the base variable or type slot.
func (context *phpExpressionContext) typedCallTarget(call phpDeferredCall, target basetypes.ToNode, meta map[string]any) (basetypes.ToNode, map[string]any) {
	if call.isDynamic {
		target.NodeKind, target.Name, target.Method, target.TypeName = basetypes.KindMethod, call.dynamicKey, call.dynamicKey, "*"
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return target, meta
	}
	receiver := ""
	switch {
	case call.isNew:
		target.NodeKind = basetypes.KindType
		receiver = context.typeReference(call.name, phpCreationType(call.node))
		target.Name, target.QualName = receiver, receiver
	case call.isStatic:
		target.NodeKind, target.Name, target.Method = basetypes.KindMethod, "", call.name
		raw := phpScopedReceiverType(call.node, call.receiver, context.source)
		if raw != "*" {
			receiver = context.typeReference(raw, call.node.ChildByFieldName("scope"))
		}
	default:
		target.NodeKind, target.Name, target.Method = basetypes.KindMethod, "", call.name
		receiver = context.valueType(call.node.ChildByFieldName("object"))
		if call.receiver != "$this" {
			meta[basetypes.MetaReceiver] = call.receiver
		}
	}
	if receiver == "" {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		target.TypeName = "*"
		return target, meta
	}
	target.TypeName = receiver
	basetypes.StampReceiverTypeEvidence(meta, context.result, receiver, basetypes.ReceiverEvidenceTyped)
	return target, meta
}

// qualifiedFunction applies namespace aliases only through their selected type namespace fact.
func (context *phpExpressionContext) qualifiedFunction(raw string, site *tsitter.Node) string {
	if strings.HasPrefix(raw, "\\") {
		return strings.TrimPrefix(raw, "\\")
	}
	if strings.HasPrefix(raw, "namespace\\") {
		return strings.Trim(context.namespaceAt(site)+"\\"+strings.TrimPrefix(raw, "namespace\\"), "\\")
	}
	parts := strings.Split(raw, "\\")
	lookup := context.lookup(parts[0], basetypes.LexicalNamespaceType, site)
	if lookup.State == basetypes.LexicalBound && lookup.Binding.Kind == basetypes.LexicalImport {
		parts[0] = lookup.Binding.TypeName
		return strings.Join(parts, "\\")
	}
	return strings.Trim(context.namespaceAt(site)+"\\"+raw, "\\")
}

// closureTarget accepts only the exact stable callable initializer recorded by the producer.
func (context *phpExpressionContext) closureTarget(lookup basetypes.LexicalLookup) string {
	if lookup.State != basetypes.LexicalBound || !lookup.Binding.Stable || lookup.Binding.CallableDeclaration == nil {
		return ""
	}
	at := *lookup.Binding.CallableDeclaration
	for _, node := range context.result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == at.Line && node.StartCol == at.Column {
			return node.ID
		}
	}
	return ""
}

// phpCreationType projects the explicit type syntax of an object creation expression.
func phpCreationType(node *tsitter.Node) *tsitter.Node {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		switch child.Type() {
		case "name", "qualified_name", "relative_name":
			return child
		}
	}
	return nil
}

// phpCallFromNode preserves each PHP call syntax category for the shared adapter.
func phpCallFromNode(node *tsitter.Node, source []byte) phpDeferredCall {
	switch node.Type() {
	case "member_call_expression", "nullsafe_member_call_expression":
		if name := node.ChildByFieldName("name"); name != nil && name.Type() != "name" {
			return phpCaptureDynamicMemberCall(node, source)
		}
		return phpCaptureMemberCall(node, source)
	case "scoped_call_expression":
		return phpCaptureScopedCall(node, source)
	case "object_creation_expression":
		return phpCaptureNewExpression(node, source)
	default:
		return phpCaptureFunctionCall(node, source)
	}
}
