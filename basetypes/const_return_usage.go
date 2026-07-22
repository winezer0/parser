package basetypes

// Return usage constants describe how a call site handles the callee's return values.
// Language parsers write this marker into Edge.Meta when emitting EdgeCalls edges.
// The marker is persisted globally and survives backend services and reindexing.
const (
	// ReturnUsageDiscarded means the return values are ignored directly.
	// This covers standalone call statements or assignments where every return value goes to a blank identifier, such as Go `_, _ = f()`.
	ReturnUsageDiscarded = "discarded"

	// ReturnUsageAssigned means the return values are received and assigned to variables or fields.
	// This covers cases where the call result is fully bound to user-defined variables or struct fields.
	ReturnUsageAssigned = "assigned"

	// ReturnUsagePartiallyIgnored means only part of the returned values are used.
	// This applies to multi-return functions where some results are received and the rest are ignored with blank identifiers, such as Go `v, _ := f()`.
	ReturnUsagePartiallyIgnored = "partially_ignored"

	// ReturnUsageReturned means the call result is returned outward by the current function.
	// This covers calls used directly in a return statement or the implicit tail return of expression functions or lambdas.
	ReturnUsageReturned = "returned"

	// ReturnUsageGoroutine means the call is launched by a Go goroutine.
	// It runs asynchronously through a `go` statement, so the return values cannot be observed by the caller.
	ReturnUsageGoroutine = "goroutine"

	// ReturnUsageDeferred means the call is deferred for later execution.
	// This represents Go `defer` calls, whose execution timing and return-value handling are special.
	ReturnUsageDeferred = "deferred"

	// ReturnUsageArgument means the return value is used as input to another call or as the receiver of a chained call.
	// The current call result is passed directly into another function or becomes the target of a chained invocation.
	ReturnUsageArgument = "argument"

	// ReturnUsageCondition means the call is used inside a conditional expression.
	// This covers calls that appear in `if`, `for`, `while`, `switch`, and similar control-flow conditions.
	ReturnUsageCondition = "condition"
)
