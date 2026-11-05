// Package cnative provides syntax shared by C and C++ extractors.
package cnative

import sitter "github.com/winezer0/parser/tsitter"

const (
	binaryExpression        = "binary_expression"
	parenthesizedExpression = "parenthesized_expression"
	identifier              = "identifier"
	leftField               = "left"
	rightField              = "right"
	operatorField           = "operator"
	plus                    = "+"
	minus                   = "-"
)

// OffsetPointerOperands returns possible pointer operands without treating the offset as a location.
func OffsetPointerOperands(node *sitter.Node, source []byte) []*sitter.Node {
	for node != nil && node.Type() == parenthesizedExpression && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if node == nil || node.Type() != binaryExpression {
		return nil
	}
	op := node.ChildByFieldName(operatorField)
	if op == nil || (op.Content(source) != plus && op.Content(source) != minus) {
		return nil
	}
	var result []*sitter.Node
	if left := node.ChildByFieldName(leftField); left != nil && left.Type() == identifier {
		result = append(result, left)
	}
	if right := node.ChildByFieldName(rightField); op.Content(source) == plus && right != nil && right.Type() == identifier {
		result = append(result, right)
	}
	return result
}
