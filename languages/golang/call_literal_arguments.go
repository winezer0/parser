package golang

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goLiteralArgumentsField = "arguments"
	goLiteralString         = "interpreted_string_literal"
	goLiteralRawString      = "raw_string_literal"
	goLiteralInteger        = "int_literal"
	goLiteralFloat          = "float_literal"
	goLiteralImaginary      = "imaginary_literal"
	goLiteralRune           = "rune_literal"
)

// stampGoLiteralArguments distinguishes syntactic constants from missing value facts.
func stampGoLiteralArguments(spec *tsemitter.EdgeSpec, call goDeferredCall, index basetypes.LexicalQuery) {
	if call.callNode == nil {
		return
	}
	arguments := call.callNode.ChildByFieldName(goLiteralArgumentsField)
	if arguments == nil {
		return
	}
	var positions []string
	var nilPositions []string
	for i := 0; i < int(arguments.NamedChildCount()); i++ {
		if goSourceFreeLiteral(arguments.NamedChild(i), index) {
			position := strconv.Itoa(basetypes.ParameterIndexFromZeroBased(i))
			if goNilLiteral(arguments.NamedChild(i)) {
				nilPositions = append(nilPositions, position)
			} else {
				positions = append(positions, position)
			}
		}
	}
	if len(positions) > 0 {
		ensureGoEdgeSpecMeta(spec)[basetypes.MetaCallLiteralArguments] = positions
	}
	if len(nilPositions) > 0 {
		ensureGoEdgeSpecMeta(spec)[basetypes.MetaCallNilArguments] = nilPositions
	}
}

// goNilLiteral unwraps actual parentheses without interpreting other expressions.
func goNilLiteral(node *sitter.Node) bool {
	for node != nil && node.Type() == goReceiverParenthesized && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node != nil && node.Type() == basetypes.GoNilLiteral
}

// goSourceFreeLiteral accepts only actual literals, with lexical proof for shadowable nil.
func goSourceFreeLiteral(node *sitter.Node, index basetypes.LexicalQuery) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case goLiteralString, goLiteralRawString, goLiteralInteger, goLiteralFloat, goLiteralImaginary, goLiteralRune:
		return true
	case goReceiverParenthesized:
		return node.NamedChildCount() == 1 && goSourceFreeLiteral(node.NamedChild(0), index)
	case basetypes.GoNilLiteral:
		if index == nil {
			return false
		}
		position := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
		return index.Lookup(basetypes.GoNilLiteral, position).State == basetypes.LexicalAbsent
	}
	return false
}
