package basetypes

const (
	MetaCallableCreatorCaller     = "callable_creator_caller"
	MetaCallableCreatorCallee     = "callable_creator_callee"
	MetaCallableCreatorCallSite   = "callable_creator_call_site"
	MetaCallableCreatorOccurrence = "callable_creator_occurrence"
)

// CallableCreator identifies the actual invocation that created a returned executable value.
type CallableCreator struct {
	Caller, Callee, CallSite, Occurrence string
}

// Valid requires complete invocation ownership without accepting symbol spellings as identity.
func (creator CallableCreator) Valid() bool {
	return creator.Caller != "" && creator.Callee != "" && creator.CallSite != "" && creator.Occurrence != ""
}

// CallableCreatorFromEdge reads a creator contract without inferring missing fields.
func CallableCreatorFromEdge(edge *Edge) CallableCreator {
	if edge == nil {
		return CallableCreator{}
	}
	caller, _ := edge.Meta[MetaCallableCreatorCaller].(string)
	callee, _ := edge.Meta[MetaCallableCreatorCallee].(string)
	site, _ := edge.Meta[MetaCallableCreatorCallSite].(string)
	occurrence, _ := edge.Meta[MetaCallableCreatorOccurrence].(string)
	return CallableCreator{Caller: caller, Callee: callee, CallSite: site, Occurrence: occurrence}
}

// CallableCreatorFromResult derives creator identity only from an actual owned call result.
func CallableCreatorFromResult(edge *Edge) CallableCreator {
	if edge == nil || edge.Kind != EdgeReturnsTo || edge.Meta[MetaReturnsToCall] != true {
		return CallableCreator{}
	}
	caller, _ := edge.Meta[MetaCallerCallable].(string)
	site, _ := edge.Meta[MetaCallSiteID].(string)
	occurrence, _ := edge.Meta[MetaOccurrenceID].(string)
	return CallableCreator{Caller: caller, Callee: edge.From, CallSite: site, Occurrence: occurrence}
}

// Apply writes only a complete creator identity to an owned invocation relation.
func (creator CallableCreator) Apply(edge *Edge) {
	if edge == nil || !creator.Valid() {
		return
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any)
	}
	edge.Meta[MetaCallableCreatorCaller] = creator.Caller
	edge.Meta[MetaCallableCreatorCallee] = creator.Callee
	edge.Meta[MetaCallableCreatorCallSite] = creator.CallSite
	edge.Meta[MetaCallableCreatorOccurrence] = creator.Occurrence
}
