package basetypes

var projectionEdgeKindSet = map[EdgeKind]struct{}{
	EdgeCoveredBy:        {},
	EdgeAccessesField:    {},
	EdgeRouteToHandler:   {},
	EdgeMethodDispatchTo: {},
}

// KnownPersistedEdgeKinds returns all edge kinds that may be persisted.
func KnownPersistedEdgeKinds() []EdgeKind {
	return filterKnownEdgeKinds(false)
}

// KnownProjectionEdgeKinds returns all query-only projection edge kinds.
func KnownProjectionEdgeKinds() []EdgeKind {
	return filterKnownEdgeKinds(true)
}

// IsProjectionEdge reports whether kind exists only in a query projection.
func IsProjectionEdge(kind EdgeKind) bool {
	_, ok := projectionEdgeKindSet[kind]
	return ok
}

func filterKnownEdgeKinds(projection bool) []EdgeKind {
	result := make([]EdgeKind, 0, len(knownEdgeKinds))
	for _, kind := range knownEdgeKinds {
		if IsProjectionEdge(kind) == projection {
			result = append(result, kind)
		}
	}
	return result
}
