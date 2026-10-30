package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	goReceiverParenthesized = "parenthesized_expression"
	goReceiverUnary         = "unary_expression"
)

// stampGoCallReceiverMode uses the existing lexical declaration at the invocation.
func stampGoCallReceiverMode(spec *tsemitter.EdgeSpec, call goDeferredCall, index basetypes.LexicalQuery, source []byte) {
	if !call.isSelector || call.callNode == nil || index == nil {
		return
	}
	position := basetypes.LexicalPosition{Line: call.line, Column: basetypes.SourceColumnFromTreeSitterColumn(call.callNode.StartPoint().Column)}
	name := call.receiver
	if function := call.callNode.ChildByFieldName(operationSyntaxFunctionField); function != nil {
		if receiver := goReceiverIdentifier(function.ChildByFieldName(operationSyntaxOperandField)); receiver != nil {
			name = receiver.Content(source)
		}
	}
	lookup := index.Lookup(name, position)
	if lookup.State != basetypes.LexicalBound {
		return
	}
	mode := ""
	switch lookup.Binding.Kind {
	case basetypes.LexicalType:
		mode = basetypes.CallReceiverExplicit
	case basetypes.LexicalVariable, basetypes.LexicalParameter:
		mode = basetypes.CallReceiverBound
	}
	if mode != "" {
		ensureGoEdgeSpecMeta(spec)[basetypes.MetaCallReceiverMode] = mode
	}
}

// goReceiverIdentifier unwraps pointer and parenthesized receivers without guessing their declaration kind.
func goReceiverIdentifier(node *tsitter.Node) *tsitter.Node {
	for node != nil && (node.Type() == goReceiverParenthesized || node.Type() == goReceiverUnary) && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}
