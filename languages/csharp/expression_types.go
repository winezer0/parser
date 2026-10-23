package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/tsitter"
)

// forCaller retains immutable indexes while selecting one expression owner.
func (context csharpExpressionContext) forCaller(callerID string) csharpExpressionContext {
	context.callerID = callerID
	return context
}

// valueType derives expression types after authoritative lexical name selection.
func (context csharpExpressionContext) valueType(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "invocation_expression":
		return context.invocationType(node)
	case "member_access_expression":
		return context.memberType(node)
	case "object_creation_expression":
		if node := node.ChildByFieldName("type"); node != nil {
			return context.typeReference(node.Content(context.src), node)
		}
	case "cast_expression", "as_expression":
		field := "type"
		if node.Type() == "as_expression" {
			field = "right"
		}
		if node := node.ChildByFieldName(field); node != nil {
			return context.typeReference(node.Content(context.src), node)
		}
	case "parenthesized_expression", "await_expression":
		return context.valueType(node.NamedChild(0))
	case "identifier", "this", "base", "predefined_type":
		return context.receiverType(node.Content(context.src), node)
	}
	return ""
}

// memberType uses the selected receiver type without inventing unknown fields.
func (context csharpExpressionContext) memberType(node *tsitter.Node) string {
	if node == nil || node.Type() != "member_access_expression" {
		return ""
	}
	receiver, name := node.ChildByFieldName("expression"), node.ChildByFieldName("name")
	if receiver == nil || name == nil {
		return ""
	}
	receiverType := context.valueType(receiver)
	return context.fields[receiverType+"::"+strings.TrimSpace(name.Content(context.src))].fieldType
}

// invocationType requires a selected lexical callee or receiver and a unique return type.
func (context csharpExpressionContext) invocationType(node *tsitter.Node) string {
	if node == nil || node.Type() != "invocation_expression" {
		return ""
	}
	call := buildCSharpDeferredCall(node, context.src)
	if call.name == "" {
		return ""
	}
	receiver, _ := csharpCallMemberParts(node.ChildByFieldName("function"))
	receiverType := ""
	selected := ""
	if receiver != nil {
		receiverType = context.valueType(receiver)
	} else {
		lookup := context.lookup(node.ChildByFieldName("function"), call.name, "")
		if lookup.State != basetypes.LexicalBound || lookup.Binding.Kind != basetypes.LexicalFunction {
			return ""
		}
		receiverType = csharpCallerReceiverType(context.callerID, context.result)
		selected = context.selectedCallableID(lookup.Binding, arity.CountFieldArguments(node, "arguments"))
	}
	if receiverType == "" {
		return ""
	}
	if context.result == nil || context.result.LexicalIndex == nil {
		return context.methods[receiverType+"::"+call.name].returnType
	}
	id := selected
	if receiver != nil {
		id = findCSharpMethodNodeIDForArity(context.result, receiverType, call.name, arity.CountFieldArguments(node, "arguments"))
	}
	for _, candidate := range context.result.Nodes {
		if candidate.ID == id {
			value, _ := candidate.Meta[basetypes.MetaReturnType].(string)
			return context.typeReference(value, node)
		}
	}
	return ""
}
