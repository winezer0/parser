package basetypes

// Coverage kinds: node kinds related to coverage-style extraction.
// Whether each kind is emitted is controlled independently by
// `.gortex.yaml` under `index.coverage.<domain>.enabled`.
// The parser registers a kind when it is first used; the registration
// rules are intentionally permissive because all defined kinds are valid.
// If a domain is disabled, the system simply stops emitting that node kind
// instead of breaking the extraction pipeline.
const (
	// KindParam represents a single function or method parameter.
	// Node ID convention: `<function-id>#param:<param-name>`.
	// EdgeParamOf binds the parameter node to its owning function.
	// EdgeTypedAs binds the parameter to its declared type.
	// This kind is only emitted when `index.function_shape.enabled` is enabled.
	KindParam NodeKind = "param"

	// KindClosure represents an anonymous function or lambda defined inside an outer function.
	// Node ID convention: `<file>::<outer-function>#closure@<line>`.
	// Calls, reads, and writes inside the closure belong to the closure node
	// rather than to the outer function.
	// EdgeMemberOf points to the outer function that owns the closure.
	// EdgeCaptures lists the outer variables captured by the closure.
	KindClosure NodeKind = "closure"

	// KindLocal represents a local variable inside a function body.
	// This includes variables declared by `x := ...`, `var x = ...`,
	// range clauses, type-switch clauses, and `for` initializer statements.
	// Node ID convention: `<owner-id>#local:<name>@+<relative-line-offset>`.
	// The `+` prefix means the number is a relative line offset, which keeps
	// the ID stable even if the outer function moves in the file.
	// EdgeMemberOf binds the local variable to its owning function or method.
	// Based on the shouldIndexForSearch rules, KindLocal nodes are excluded
	// from the BM25 search index to avoid flooding name searches with common
	// locals like `err`, `data`, `n`, or `i`.
	// Data-flow analysis such as `flow_between` or `taint_paths` still uses
	// edges like EdgeValueFlow, EdgeArgOf, and EdgeReturnsTo that point to
	// local-variable nodes. Callers that need locals can filter by node kind.
	KindLocal NodeKind = "local"

	// KindGenericParam represents a type parameter declared by a function or type.
	// Node ID convention: `<owner-id>#tparam:<param-name>`.
	KindGenericParam NodeKind = "generic_param"
)
