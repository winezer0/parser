package endpoints

import "github.com/winezer0/parser/tsitter"

const (
	awaitedResultExpression  = "await_expression"
	pythonAwaitExpression    = "await"
	awaitedResultParenthesis = "parenthesized_expression"
	awaitedResultNonNull     = "non_null_expression"
)

// CallResultAwaited reports an actual await around this call without crossing another computation.
func CallResultAwaited(call *tsitter.Node) bool {
	if call == nil {
		return false
	}
	for parent := call.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case awaitedResultExpression, pythonAwaitExpression:
			return true
		case awaitedResultParenthesis, awaitedResultNonNull:
			continue
		default:
			return false
		}
	}
	return false
}
