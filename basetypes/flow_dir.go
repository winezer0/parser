package basetypes

// FlowDir describes the semantic direction of an edge in a flow profile.
type FlowDir string

const (
	FlowForward FlowDir = "forward"
	FlowReverse FlowDir = "reverse"
	FlowNone    FlowDir = "none"
)

// FlowProfile selects the semantic graph exposed to a flow query.
type FlowProfile string

const (
	FlowCall     FlowProfile = "call"
	FlowData     FlowProfile = "data"
	FlowEvent    FlowProfile = "event"
	FlowContract FlowProfile = "contract"
	FlowRelation FlowProfile = "relation"
)

// FlowDirOf returns the semantic direction of kind in profile.
func FlowDirOf(profile FlowProfile, kind EdgeKind) FlowDir {
	switch profile {
	case FlowCall:
		switch kind {
		case EdgeCalls, EdgeInstantiates, EdgeSpawns, EdgeFrameworkEntry,
			EdgeDispatchesTo, EdgeRouteDispatches:
			return FlowForward
		case EdgeImplements, EdgeExtends, EdgeOverrides, EdgeProvides:
			return FlowReverse
		}
	case FlowData:
		switch kind {
		case EdgeValueFlow, EdgeArgOf, EdgeReturnsTo, EdgeCaptures, EdgeWrites, EdgeSends:
			return FlowForward
		case EdgeReads, EdgeRecvs:
			return FlowReverse
		}
	case FlowEvent:
		switch kind {
		case EdgeEmits, EdgeProducesTopic:
			return FlowForward
		case EdgeListensOn, EdgeConsumesTopic:
			return FlowReverse
		}
	case FlowContract:
		switch kind {
		case EdgeConsumes, EdgeMatches, EdgeBridges:
			return FlowForward
		case EdgeProvides:
			return FlowReverse
		}
	case FlowRelation:
		return FlowForward
	}
	return FlowNone
}

// FlowKinds returns the default edge kinds for profile.
func FlowKinds(profile FlowProfile) []EdgeKind {
	switch profile {
	case FlowCall:
		return []EdgeKind{EdgeCalls, EdgeInstantiates, EdgeSpawns, EdgeFrameworkEntry, EdgeDispatchesTo, EdgeRouteDispatches}
	case FlowData:
		return []EdgeKind{EdgeValueFlow, EdgeArgOf, EdgeReturnsTo, EdgeCaptures, EdgeWrites, EdgeReads, EdgeSends, EdgeRecvs}
	case FlowEvent:
		return []EdgeKind{EdgeEmits, EdgeListensOn, EdgeProducesTopic, EdgeConsumesTopic}
	case FlowContract:
		return []EdgeKind{EdgeProvides, EdgeConsumes, EdgeMatches, EdgeBridges}
	case FlowRelation:
		return append([]EdgeKind(nil), knownEdgeKinds...)
	default:
		return nil
	}
}

// IsProjectionEdge reports whether kind exists only in a query projection.
func IsProjectionEdge(kind EdgeKind) bool {
	switch kind {
	case EdgeDispatchesTo, EdgeRouteDispatches, EdgeOverrides, EdgeAccessesField,
		EdgeExecutesProcess, EdgeCoveredBy, EdgeCrossRepoCalls,
		EdgeCrossRepoImplements, EdgeCrossRepoExtends:
		return true
	default:
		return false
	}
}
