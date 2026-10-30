package rust

import "github.com/winezer0/parser/tsitter"

const (
	rustTailStatement    = "expression_statement"
	rustTailIf           = "if_expression"
	rustTailElse         = "else_clause"
	rustTailSemicolon    = ";"
	rustTailBody         = "body"
	rustTailConsequence  = "consequence"
	rustTailAlternative  = "alternative"
	rustTailLineComment  = "line_comment"
	rustTailBlockComment = "block_comment"
	rustTailMatch        = "match_expression"
	rustTailMatchBlock   = "match_block"
	rustTailMatchArm     = "match_arm"
	rustTailValue        = "value"
)

// rustTailReturnValue follows value-preserving tail blocks and if/else branches to their actual callable.
func rustTailReturnValue(node *tsitter.Node) bool {
	matchValue := false
	for parent := node.Parent(); parent != nil; parent = node.Parent() {
		switch parent.Type() {
		case operationSyntaxBlock:
			if !rustLastTailChild(parent, node) {
				return false
			}
		case rustTailStatement:
			if parent.NamedChildCount() != 1 || rustTailHasSemicolon(parent) {
				return false
			}
		case rustTailElse:
			if parent.NamedChildCount() != 1 {
				return false
			}
		case rustTailIf:
			if !rustTailBranch(parent, node) {
				return false
			}
		case rustTailMatchArm:
			value := parent.ChildByFieldName(rustTailValue)
			if value == nil || !value.Equal(node) {
				return false
			}
		case rustTailMatchBlock:
			if node.Type() != rustTailMatchArm {
				return false
			}
		case rustTailMatch:
			body := parent.ChildByFieldName(rustTailBody)
			if body == nil || !body.Equal(node) {
				return false
			}
			matchValue = true
		case operationSyntaxReturnExpression:
			return matchValue && parent.NamedChildCount() == 1 && parent.NamedChild(0).Equal(node)
		case operationCallableKind0, operationCallableKind1:
			body := parent.ChildByFieldName(rustTailBody)
			return body != nil && body.Equal(node)
		default:
			return false
		}
		node = parent
	}
	return false
}

// rustLastTailChild ignores trailing comments while retaining semicolons and later executable statements.
func rustLastTailChild(block, node *tsitter.Node) bool {
	for index := int(block.NamedChildCount()) - 1; index >= 0; index-- {
		child := block.NamedChild(index)
		if child.Type() != rustTailLineComment && child.Type() != rustTailBlockComment {
			return child.Equal(node)
		}
	}
	return false
}

// rustTailHasSemicolon distinguishes statement evaluation from a block's returned value.
func rustTailHasSemicolon(statement *tsitter.Node) bool {
	for index := uint32(0); index < statement.ChildCount(); index++ {
		if statement.Child(int(index)).Type() == rustTailSemicolon {
			return true
		}
	}
	return false
}

// rustTailBranch excludes conditions and requires an alternative for a value-producing if expression.
func rustTailBranch(parent, node *tsitter.Node) bool {
	consequence, alternative := parent.ChildByFieldName(rustTailConsequence), parent.ChildByFieldName(rustTailAlternative)
	return consequence != nil && alternative != nil && (consequence.Equal(node) || alternative.Equal(node))
}
