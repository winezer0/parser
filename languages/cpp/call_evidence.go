package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// callEvidence keeps lexical occupancy separate from member dispatch evidence.
func (context *cppDeclarationContext) callEvidence(call cppDeferredCall) (map[string]any, string) {
	meta := map[string]any{basetypes.MetaLexicalState: basetypes.LexicalUnknown, basetypes.MetaLexicalNamespace: ""}
	if call.node == nil {
		return meta, ""
	}
	if call.isNew {
		typeNode := call.node.ChildByFieldName("type")
		if typeNode != nil {
			name := cppNormalizeTypeName(typeNode.Content(context.source))
			meta[basetypes.MetaLexicalName] = name
			meta[basetypes.MetaLexicalState] = context.lookup(typeNode, name, "").State
			return meta, context.typeReference(typeNode, 0)
		}
		return meta, ""
	}
	function := call.node.ChildByFieldName("function")
	if function == nil {
		return meta, ""
	}
	base := cppLexicalBase(function)
	if base == nil {
		return meta, ""
	}
	name := base.Content(context.source)
	selected := context.lookup(base, name, "")
	meta[basetypes.MetaLexicalName] = name
	meta[basetypes.MetaLexicalState] = selected.State
	if function.Type() == "template_function" {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return meta, ""
	}
	if function.Type() == "qualified_identifier" {
		if selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType {
			return meta, selected.Binding.TypeName
		}
		meta[basetypes.MetaLookupQualifiedName] = strings.TrimPrefix(function.Content(context.source), "::")
		return meta, ""
	}
	if function.Type() == "field_expression" {
		if receiverNode := cppFieldExpressionReceiverNode(function); receiverNode != nil {
			meta[basetypes.MetaReceiverPath] = receiverNode.Content(context.source)
		}
		receiver := context.valueType(cppFieldExpressionReceiverNode(function), 0)
		if receiver == "" {
			receiver = context.externalUninitializedCallType(base, selected)
		}
		if receiver == "" {
			meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		}
		return meta, receiver
	}
	adl := context.adlBoundary(call.node)
	if function.Type() != "identifier" {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
	} else if (selected.State == basetypes.LexicalAbsent || selected.Binding.Kind == basetypes.LexicalFunction) && adl.possible {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		// An ordinary declaration remains a possible target when ADL adds alternatives.
		if !adl.additionalNamespace && selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalFunction {
			meta[basetypes.MetaLexicalState] = basetypes.LexicalBound
			meta[basetypes.MetaCandidate] = true
			meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
		}
	}
	return meta, ""
}

// externalUninitializedCallType records a qualified external declaration only for member dispatch.
func (context *cppDeclarationContext) externalUninitializedCallType(base *sitter.Node, selected basetypes.LexicalLookup) string {
	if base == nil || base.Type() != "identifier" || selected.State != basetypes.LexicalUninitialized ||
		selected.Deferred || !basetypes.HasLexicalStorageBinding(selected) {
		return ""
	}
	token := context.sites[selected.Binding.Declaration]
	if token == nil || cppIndirectDeclarator(token) {
		return ""
	}
	selected.State = basetypes.LexicalBound
	receiver := context.selectedType(selected, 0)
	root, _, qualified := strings.Cut(receiver, "::")
	if !qualified || root == "" {
		return ""
	}
	namespace := context.lookup(base, root, "")
	if namespace.State != basetypes.LexicalAbsent || namespace.Dynamic || namespace.Deferred {
		return ""
	}
	return receiver
}

type cppADLBoundary struct {
	possible            bool
	additionalNamespace bool
}

// adlBoundary prevents ordinary lookup from proving dispatch when class arguments can add candidates.
func (context *cppDeclarationContext) adlBoundary(call *sitter.Node) cppADLBoundary {
	var boundary cppADLBoundary
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil {
		return boundary
	}
	for index := 0; index < int(arguments.NamedChildCount()); index++ {
		argument := arguments.NamedChild(index)
		if argument.Type() == "lambda_expression" {
			return cppADLBoundary{possible: true, additionalNamespace: true}
		}
		typeName := context.valueType(argument, 0)
		if typeName != "" && !cppBuiltinType(typeName) {
			boundary.possible = true
			boundary.additionalNamespace = boundary.additionalNamespace || strings.Contains(typeName, "::")
		}
	}
	return boundary
}

// cppBuiltinType identifies types without argument-dependent associated namespaces.
func cppBuiltinType(name string) bool {
	switch name {
	case "void", "bool", "char", "signed char", "unsigned char", "wchar_t", "char8_t", "char16_t", "char32_t", "short", "short int", "unsigned short", "int", "unsigned", "unsigned int", "long", "long int", "unsigned long", "long long", "unsigned long long", "float", "double", "long double":
		return true
	}
	return false
}

// cppLexicalBase extracts the actual lookup slot without selecting a declaration.
func cppLexicalBase(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "type_identifier", "namespace_identifier", "this":
		return node
	case "field_expression":
		return cppLexicalBase(cppFieldExpressionReceiverNode(node))
	case "call_expression":
		return cppLexicalBase(node.ChildByFieldName("function"))
	case "qualified_identifier":
		return cppLexicalBase(node.ChildByFieldName("scope"))
	case "template_function":
		return cppLexicalBase(node.ChildByFieldName("name"))
	case "parenthesized_expression", "pointer_expression":
		if node.NamedChildCount() == 1 {
			return cppLexicalBase(node.NamedChild(0))
		}
	}
	return nil
}

// fieldEvidence persists the selected base slot even when member dispatch is unknown.
func (context *cppDeclarationContext) fieldEvidence(node *sitter.Node, receiver string) (string, map[string]any) {
	meta := map[string]any{basetypes.MetaLexicalState: basetypes.LexicalUnknown, basetypes.MetaLexicalNamespace: ""}
	if receiverNode := cppFieldExpressionReceiverNode(node); receiverNode != nil {
		meta[basetypes.MetaReceiverPath] = receiverNode.Content(context.source)
	}
	if base := cppLexicalBase(node); base != nil {
		name := base.Content(context.source)
		meta[basetypes.MetaLexicalName] = name
		meta[basetypes.MetaLexicalState] = context.lookup(base, name, "").State
	}
	if receiver != "" {
		basetypes.StampReceiverTypeEvidence(meta, context.result, receiver, basetypes.ReceiverEvidenceTyped)
		return receiver, meta
	}
	meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
	meta[basetypes.MetaReceiverEvidence] = basetypes.ReceiverEvidenceNone
	return "*", meta
}

// selectedCallable projects a stable direct lambda initializer by its exact source identity.
func (context *cppDeclarationContext) selectedCallable(call cppDeferredCall) basetypes.ToNode {
	if call.isMember || call.isNew || context == nil || context.result == nil {
		return basetypes.ToNode{}
	}
	selected := context.lookup(call.node, call.name, "")
	if selected.State != basetypes.LexicalBound || selected.Binding.CallableDeclaration == nil {
		return basetypes.ToNode{}
	}
	at := *selected.Binding.CallableDeclaration
	for _, node := range context.result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == at.Line && node.StartCol == at.Column {
			return basetypes.ToNode{ID: node.ID, IsResolved: true, ArgCount: call.argCount}
		}
	}
	return basetypes.ToNode{}
}
