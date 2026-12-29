package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsitter"
)

// rustCallFromNode preserves syntax classification for structural and value-flow callers.
func rustCallFromNode(node *tsitter.Node, source []byte) rustDeferredCall {
	call := rustDeferredCall{node: node, line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)}
	function := rustCallFunction(node)
	if function == nil {
		return call
	}
	switch function.Type() {
	case "field_expression":
		call.isSelector = true
		if field := function.ChildByFieldName("field"); field != nil {
			call.name = field.Content(source)
		}
		if receiver := function.ChildByFieldName("value"); receiver != nil {
			call.receiver = receiver.Content(source)
		}
	case "scoped_identifier":
		call.path = function.Content(source)
		_, call.name = splitRustPathReceiverAndMethod(call.path)
	default:
		call.name = function.Content(source)
	}
	return call
}

// rustCallFunction unwraps explicit type arguments without changing the callable expression.
func rustCallFunction(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	function := node.ChildByFieldName("function")
	for function != nil && function.Type() == "generic_function" {
		function = function.ChildByFieldName("function")
	}
	return function
}

// rustBaseReference finds the actual root token rather than a dotted expression spelling.
func rustBaseReference(node *tsitter.Node) *tsitter.Node {
	for node != nil {
		switch node.Type() {
		case "identifier", "type_identifier", "self", "super", "crate":
			return node
		case "field_expression":
			node = node.ChildByFieldName("value")
		case "scoped_identifier", "scoped_type_identifier":
			node = node.ChildByFieldName("path")
		case "generic_function":
			node = node.ChildByFieldName("function")
		case "call_expression":
			node = node.ChildByFieldName("function")
		case "reference_expression", "parenthesized_expression":
			node = node.NamedChild(0)
		default:
			return nil
		}
	}
	return nil
}

// callTarget uses one lexical decision before trait/associated/member-specific dispatch.
func (context rustExpressionContext) callTarget(call rustDeferredCall) (basetypes.ToNode, map[string]any) {
	target := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: call.name, Language: basetypes.LanguageRust, IsResolved: false}
	if call.node != nil {
		target.ArgCount = arity.CountFieldArguments(call.node, "arguments")
	}
	meta := map[string]any{}
	if call.node == nil {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return target, meta
	}
	function := rustCallFunction(call.node)
	namespace := ""
	if call.isConsole {
		function = call.node.ChildByFieldName("macro")
		namespace = basetypes.LexicalNamespaceMacro
	}
	base := rustBaseReference(function)
	if call.path != "" {
		namespace = basetypes.LexicalNamespaceType
		meta[basetypes.MetaRustPath] = call.path
	}
	if call.isSelector && function != nil {
		receiver := function.ChildByFieldName("value")
		base = rustBaseReference(receiver)
		meta[basetypes.MetaRustRecv] = call.receiver
		meta[basetypes.MetaCallReceiverMode] = basetypes.CallReceiverBound
		if receiver != nil && receiver.Type() == "identifier" {
			meta[basetypes.MetaReceiver] = receiver.Content(context.source)
		}
	}
	name := ""
	if base != nil {
		name = base.Content(context.source)
	}
	lookup := context.lookup(name, namespace, base)
	meta[basetypes.MetaLexicalName], meta[basetypes.MetaLexicalNamespace], meta[basetypes.MetaLexicalState] = name, namespace, lookup.State
	if lookup.Binding.Declaration.Line > 0 {
		rustStampDeclaration(meta, context.sites[lookup.Binding.Declaration])
	}
	if lookup.State != basetypes.LexicalBound {
		return target, meta
	}
	if lookup.Binding.Kind == basetypes.LexicalImport {
		meta[basetypes.MetaImportLocalName] = name
		meta[basetypes.MetaImportPath] = lookup.Binding.TypeName
	}
	if !call.isSelector && call.path == "" {
		if lookup.Binding.Kind == basetypes.LexicalFunction {
			if id := context.graphDeclaration(lookup.Binding); id != "" {
				return basetypes.ToNode{ID: id, IsResolved: true, ArgCount: target.ArgCount}, meta
			}
		}
		if lookup.Binding.Kind == basetypes.LexicalVariable {
			if id := context.callableTarget(lookup.Binding); id != "" {
				return basetypes.ToNode{ID: id, IsResolved: true, ArgCount: target.ArgCount}, meta
			}
		}
		return target, meta
	}
	return context.memberCallTarget(call, target, meta, base)
}

// callableTarget consumes immutable initializer evidence without reinterpreting variable names.
func (context rustExpressionContext) callableTarget(binding basetypes.LexicalBindingFact) string {
	if binding.Kind != basetypes.LexicalVariable || !binding.Stable {
		return ""
	}
	if id := context.closureDeclaration(binding); id != "" {
		return id
	}
	if selected := dynamicdispatch.SourceCallableValue(context.result, binding); selected != nil {
		return selected.ID
	}
	return ""
}

// memberCallTarget applies typed dispatch only after the root lexical slot is selected.
func (context rustExpressionContext) memberCallTarget(call rustDeferredCall, target basetypes.ToNode, meta map[string]any, base *tsitter.Node) (basetypes.ToNode, map[string]any) {
	receiver := ""
	if call.isSelector {
		target.NodeKind, target.Name, target.Method = basetypes.KindMethod, "", call.name
		receiver = context.valueType(rustCallFunction(call.node).ChildByFieldName("value"))
	}
	if call.path != "" {
		raw, _ := splitRustPathReceiverAndMethod(call.path)
		receiver = context.typeReference(raw, base)
	}
	if receiver == "" {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return target, meta
	}
	if call.isSelector {
		receiver = context.memberReceiver(receiver, call.name, true, base)
	} else {
		receiver = resolveRustTypeForMembers(receiver)
	}
	basetypes.StampReceiverTypeEvidence(meta, context.result, receiver, basetypes.ReceiverEvidenceTyped)
	if call.isSelector {
		meta[basetypes.MetaCallReceiverMode] = basetypes.CallReceiverBound
	} else {
		meta[basetypes.MetaCallReceiverMode] = basetypes.CallReceiverExplicit
	}
	target.TypeName = receiver
	if id := findRustMethodNodeID(context.methods, receiver, call.name); id != "" {
		return basetypes.ToNode{ID: id, IsResolved: true, ArgCount: rustMethodArgCount(context.result, id)}, meta
	}
	if call.path != "" && strings.Contains(call.path, "::") {
		target.Method = call.name
	}
	return target, meta
}

// closureDeclaration projects an already-selected local initializer to its closure graph node.
func (context rustExpressionContext) closureDeclaration(binding basetypes.LexicalBindingFact) string {
	if !binding.Stable || binding.CallableDeclaration == nil {
		return ""
	}
	site := context.sites[binding.Declaration]
	if site == nil || site.Parent() == nil || site.Parent().Type() != "let_declaration" {
		return ""
	}
	value := site.Parent().ChildByFieldName("value")
	if value == nil || value.Type() != "closure_expression" {
		return ""
	}
	at := rustPosition(value)
	if at != *binding.CallableDeclaration {
		return ""
	}
	if selected := dynamicdispatch.SourceCallableValue(context.result, binding); selected != nil && selected.Kind == basetypes.KindClosure {
		return selected.ID
	}
	return ""
}

// dynamicCall obtains symbol-loader evidence only from the selected receiver declaration.
func (context rustExpressionContext) dynamicCall(call rustDeferredCall) rustDeferredCall {
	if !call.isSelector || call.node == nil {
		return call
	}
	function := rustCallFunction(call.node)
	if function == nil {
		return call
	}
	base := rustBaseReference(function.ChildByFieldName("value"))
	if base == nil {
		return call
	}
	lookup := context.lookup(base.Content(context.source), "", base)
	if lookup.State != basetypes.LexicalBound {
		return call
	}
	site := context.sites[lookup.Binding.Declaration]
	if site == nil || site.Parent() == nil || site.Parent().Type() != "let_declaration" {
		return call
	}
	value := site.Parent().ChildByFieldName("value")
	if value == nil {
		return call
	}
	if key, ok := rustDynamicSymbolKey(value.Content(context.source)); ok {
		call.isDynamic, call.dynamicKey = true, key
	}
	return call
}
