package basetypes

// ReturnBindingOrigin refines only an inferred, fully identified call-result binding.
// It proves the result slot assignment, not that an argument contributes to the result.
func ReturnBindingOrigin(edge *Edge, isResolved func(string) bool) string {
	if edge == nil {
		return OriginUnknown
	}
	if edge.Kind != EdgeReturnsTo || edge.Origin != OriginASTInferred || IsCandidateValueEdge(edge) ||
		edge.Meta[MetaValueAssumption] == ValueAssumptionOpaqueCall {
		return edge.Origin
	}
	fact := DataflowFactFromEdge(edge)
	if !fact.ReturnsToCall || !fact.HasReturnIndex || fact.ReturnIndex < 0 || fact.CallerCallable == "" ||
		edge.From == fact.CallerCallable {
		return edge.Origin
	}
	if fact.CallSiteID == "" && (edge.SourceFile == "" || edge.Line <= 0 || edge.SourceCol <= 0) {
		return edge.Origin
	}
	if fact.CalleeTarget != edge.From && isResolved(fact.CalleeTarget) || !isResolved(edge.From) || !isResolved(edge.To) {
		return edge.Origin
	}
	return OriginASTResolved
}

// ArgumentMetadata preserves invocation identity independently of argument-specific evidence.
func (fact CallFact) ArgumentMetadata(argument CallArgumentFact) map[string]any {
	meta := fact.invocationMetadata(argument.Meta)
	meta[MetaArgIndex] = argument.Position
	return meta
}

// ResultMetadata preserves invocation identity alongside result-specific evidence.
func (fact CallFact) ResultMetadata(result CallResultFact) map[string]any {
	meta := fact.invocationMetadata(result.Meta)
	if fact.Caller != "" && fact.Callee != "" {
		meta[MetaReturnsToCall] = true
		meta[MetaReturnPosition] = result.Position
	}
	return meta
}

// invocationMetadata owns shared call identity projection for language materializers.
func (fact CallFact) invocationMetadata(input map[string]any) map[string]any {
	meta := cloneFactMeta(input)
	if meta == nil {
		meta = map[string]any{}
	}
	if fact.Caller != "" {
		meta[MetaCallerCallable] = fact.Caller
	}
	if fact.Callee != "" {
		meta[MetaCalleeTarget] = fact.Callee
	}
	if fact.CallSiteID != "" {
		meta[MetaCallSiteID] = fact.CallSiteID
	}
	if fact.OccurrenceID != "" {
		meta[MetaOccurrenceID] = fact.OccurrenceID
	}
	return meta
}
