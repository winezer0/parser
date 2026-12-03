package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	goSyntaxRangeClause = "range_clause"
	goSyntaxIncrement   = "inc_statement"
	goSyntaxDecrement   = "dec_statement"
	goSyntaxAddressOf   = "&"
)

// modifiedReturnParameters rejects direct-pass-through proofs exposed to mutation.
// This bounded summary does not solve callee control flow: any write or address
// exposure, including a captured-cell write, invalidates the original argument proof.
// Unsupported fields retain missing evidence instead of resurrecting killed inputs
// (TestReviewReturnedReassignedParameter and TestGoReturnSummaryMutationBoundaries).
func (w *goFlowWalker) modifiedReturnParameters(body *sitter.Node) map[string]bool {
	modified := map[string]bool{}
	walkGoNodes(body, func(node *sitter.Node) bool {
		switch node.Type() {
		case operationSyntaxAssignmentStatement, operationSyntaxShortVarDeclaration, goSyntaxRangeClause:
			for _, target := range expressionList(node.ChildByFieldName(operationSyntaxLeftField)) {
				w.markModifiedReturnParameter(target, modified)
			}
		case goSyntaxIncrement, goSyntaxDecrement:
			w.markModifiedReturnParameter(node.NamedChild(0), modified)
		case operationSyntaxUnaryExpression:
			operator := node.ChildByFieldName("operator")
			if operator != nil && operator.Content(w.src) == goSyntaxAddressOf {
				w.markModifiedReturnParameter(node.ChildByFieldName(operationSyntaxOperandField), modified)
			}
		}
		return true
	})
	return modified
}

// markModifiedReturnParameter respects real declaration identity even at a shadowing short declaration.
func (w *goFlowWalker) markModifiedReturnParameter(node *sitter.Node, modified map[string]bool) {
	node = goUnwrapParenthesized(node)
	if node == nil || node.Type() != goBindingIdentifier {
		return
	}
	binding, declared := goDeclaredBinding(w.em, goLexicalPositionAt(node))
	if !declared {
		lookup := w.em.Result.LexicalIndex.Lookup(node.Content(w.src), goLexicalPositionAt(node))
		if lookup.Dynamic {
			return
		}
		binding = lookup.Binding
	}
	if binding.Kind == basetypes.LexicalParameter {
		if parameter := goFlowDeclarationNode(w.em, binding); parameter != nil {
			modified[parameter.ID] = true
		}
	}
}
