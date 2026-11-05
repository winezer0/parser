package basetypes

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
	return meta
}
