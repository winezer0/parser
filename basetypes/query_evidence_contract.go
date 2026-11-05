package basetypes

// QueryResolutionState describes a query-time relation, independently of persisted resolution.
type QueryResolutionState string

const (
	// QueryStateResolved identifies one concrete target.
	QueryStateResolved QueryResolutionState = "resolved"
	// QueryStatePotential identifies a possible projected relation.
	QueryStatePotential QueryResolutionState = "potential"
	// QueryStateUnresolved identifies an unresolved target.
	QueryStateUnresolved QueryResolutionState = "unresolved"
	// GapAccessValueFlowUnproven means access alone cannot establish value propagation.
	GapAccessValueFlowUnproven = "access_value_flow_unproven"
	// GapCallbackContextUnsupported retains uncertainty at a callback invocation boundary.
	GapCallbackContextUnsupported = "callback_context_unsupported"
)

// QueryResolutionStates returns every supported query relation state in canonical order.
func QueryResolutionStates() []QueryResolutionState {
	return []QueryResolutionState{QueryStateResolved, QueryStatePotential, QueryStateUnresolved}
}

// IsQueryResolutionState reports whether state belongs to the query evidence contract.
func IsQueryResolutionState(state QueryResolutionState) bool {
	switch state {
	case QueryStateResolved, QueryStatePotential, QueryStateUnresolved:
		return true
	default:
		return false
	}
}
