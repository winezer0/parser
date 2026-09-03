package basetypes

// Query projection edge kinds are derived from persisted graph relations.
// They share EdgeKind with persisted edges so query and flow APIs can expose a
// single relation vocabulary, but parser and indexer stages must not persist
// these kinds directly.
const (
	// EdgeCoveredBy is the projected reverse of EdgeTests with coverage metadata.
	EdgeCoveredBy EdgeKind = "covered_by"

	// EdgeAccessesField merges EdgeReads and EdgeWrites targeting field nodes.
	// Metadata access distinguishes read and write operations.
	EdgeAccessesField EdgeKind = "accesses_field"

	// EdgeRouteToHandler projects a route contract to its handler.
	EdgeRouteToHandler EdgeKind = "route_to_handler"

	// EdgeMethodDispatchTo projects an abstract or parent method to a possible dispatch target.
	EdgeMethodDispatchTo EdgeKind = "method_dispatch_to"
)
