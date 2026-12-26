package callsyntax

import "github.com/winezer0/parser/tsitter"

const (
	awaitedResultExpression  = "await_expression"
	pythonAwaitExpression    = "await"
	cppAwaitExpression       = "co_await_expression"
	awaitedResultParenthesis = "parenthesized_expression"
	awaitedResultNonNull     = "non_null_expression"
	awaitedResultAs          = "as_expression"
	awaitedResultSatisfies   = "satisfies_expression"
	awaitedResultAssertion   = "type_assertion"
	awaitedResultMaxHops     = 32
)

// CallResultAwaited reports an actual await around this call without crossing another computation.
func CallResultAwaited(call *tsitter.Node) bool {
	if call == nil {
		return false
	}
	parent := call.Parent()
	for hops := 0; parent != nil && hops < awaitedResultMaxHops; hops, parent = hops+1, parent.Parent() {
		switch parent.Type() {
		case awaitedResultExpression, pythonAwaitExpression, cppAwaitExpression:
			return true
		case awaitedResultParenthesis, awaitedResultNonNull, awaitedResultAs, awaitedResultSatisfies, awaitedResultAssertion:
			continue
		default:
			return false
		}
	}
	return false
}
