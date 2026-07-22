package basetypes

// IdentityHash computes the full unique identity hash for the current edge
// (128-bit).
// The hash is based on the source node, destination node, relation kind,
// file path, line number, and resolution origin (Origin).
//
// This hash is intentionally different from the logical deduplication key used
// by the adjacency index:
// the normal dedup key does not include Origin, so an edge can be updated
// in place when its resolution source is upgraded without creating a new
// record. IdentityHash includes Origin as a core component, so two edges that
// differ only by resolution source are still treated as distinct identities.
// This makes implicit provenance changes observable.
//
// If Origin must be changed for an edge already stored in the graph, follow
// the standard provenance update flow: retire the old identity and create a
// new one. That change should only be made through Graph.SetEdgeProvenance.
func (e *Edge) IdentityHash() EdgeHash {
	return HashEdgeIdentity(EdgeKeyOf(e), e.Origin)
}

// IsSpeculative reports whether the current edge is speculative.
// Such edges are hidden from ordinary query results unless explicitly enabled.
func (e *Edge) IsSpeculative() bool {
	if e == nil || e.Meta == nil {
		return false
	}
	v, _ := e.Meta[MetaSpeculative].(bool)
	return v
}

// MetaReturnUsage returns the recorded return-value usage marker for a call
// edge. Non-call edges, unmarked cases, or nil edges all return an empty
// string.
func (e *Edge) MetaReturnUsage() string {
	// Return empty immediately if the edge or its metadata is nil.
	if e == nil || e.Meta == nil {
		return ""
	}
	// Read the return-value usage marker from metadata.
	s, _ := e.Meta[MetaReturnUsage].(string)
	return s
}
