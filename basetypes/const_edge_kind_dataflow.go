package basetypes

// Data-flow and concurrency edge kinds.
const (
	// EdgeCaptures links a closure node to an external variable or identifier it captures.
	EdgeCaptures EdgeKind = "captures"

	// EdgeSpawns marks an edge generated when a function starts an asynchronous task.
	// It applies to goroutines, async functions, promises, worker pools, and similar patterns.
	// It is generated separately from EdgeCalls so queries can filter by call type.
	// Metadata mode values include goroutine, async, promise, and worker_pool.
	EdgeSpawns EdgeKind = "spawns"

	// EdgeSends and EdgeRecvs represent send and receive relations between code and channel-like variables.
	// The actual channel type can be queried through the variable's EdgeTypedAs edge.
	EdgeSends EdgeKind = "sends"
	EdgeRecvs EdgeKind = "recvs"

	// Lightweight code property graph data-flow base relations.
	// These edges build a data dependency layer on top of the call graph,
	// allowing agents to trace data flow through graph traversal without line-by-line source inspection.
	//
	// Local variables use canonical ToNode IDs and are materialized as KindLocal nodes.
	// EdgeMemberOf records their owning function, method, or closure; ownership is
	// never encoded into or recovered from the node ID.
	// Search indexing filters local nodes to avoid polluting normal name queries.
	// Canonical local IDs are valid edge endpoints and support BFS traversal.

	// EdgeValueFlow links a value-producing location to a value-consuming location inside the same function, method, or closure.
	// It captures internal program data dependencies such as:
	// assignment left-hand sides versus right-hand sides, range sources versus induction variables, and return values versus function symbols.
	// Because both endpoints are inside the same enclosing function, this dependency is fully resolved during extraction.
	// Source classification is ast_resolved by construction.
	EdgeValueFlow EdgeKind = "value_flow"

	// EdgeArgOf links an argument expression at a call site to the corresponding parameter of the target function.
	// It models cross-function parameter binding, with data flowing from caller argument to callee parameter.
	// The initial parsing logic matches EdgeCalls and first points to the target function.
	// In a later indexing phase, metadata arg_position is used to rewrite the destination
	// from the function ID to the concrete parameter node ID.
	EdgeArgOf EdgeKind = "arg_of"

	// EdgeReturnsTo links a called function to the variable that receives its return value at the call site.
	// For example, `x := f(...)` generates data flow from the called function to the left-hand variable of the assignment.
	// Likewise, `return f(...)` links the called function to the enclosing function's return boundary.
	// A direct `return value` is not a call result and must use EdgeValueFlow from value to the enclosing function.
	// The parser first stores the owning caller ID and placeholders in metadata such as returns_to_call and call_line.
	// A later indexing phase combines this with same-caller, same-line EdgeCalls edges to rewrite the source
	// to the resolved called-function ID.
	EdgeReturnsTo EdgeKind = "returns_to"
)
