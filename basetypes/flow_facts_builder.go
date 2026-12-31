package basetypes

import "strconv"

// HasBaseCompleteCall reports whether BaseValueFlow fully materialized a call.
func (c *FlowFactBuilder) HasBaseCompleteCall(caller, callee string, line int) bool {
	if c == nil || !c.Collected {
		return false
	}
	for _, fact := range c.Calls {
		if fact.Caller == caller && fact.Callee == callee && fact.CallLine == line && fact.BaseComplete {
			return true
		}
	}
	return false
}

// HasBaseCompleteCallAt reports whether BaseValueFlow completed this exact call site.
func (c *FlowFactBuilder) HasBaseCompleteCallAt(caller, callee string, line, col int) bool {
	if c == nil || !c.Collected {
		return false
	}
	for _, fact := range c.Calls {
		if fact.Caller == caller && fact.Callee == callee && fact.CallLine == line && fact.CallCol == col && fact.BaseComplete {
			return true
		}
	}
	return false
}

// HasBaseCompleteCallAtIdentity checks one exact call occurrence when nested calls share a source start.
func (c *FlowFactBuilder) HasBaseCompleteCallAtIdentity(caller, callee string, line, col int, siteID, occurrenceID string) bool {
	if c == nil || !c.Collected {
		return false
	}
	if siteID == "" || occurrenceID == "" {
		return c.HasBaseCompleteCallAt(caller, callee, line, col)
	}
	_, ok := c.baseCalls[callFactIdentityKey(CallFact{Caller: caller, Callee: callee, CallLine: line, CallCol: col,
		CallSiteID: siteID, OccurrenceID: occurrenceID})]
	return ok
}

// HasBaseCompleteCallAtIdentity reports whether the immutable snapshot contains this exact invocation.
func (f *FlowFacts) HasBaseCompleteCallAtIdentity(caller, callee string, line, col int, siteID, occurrenceID string) bool {
	if f == nil || !f.collected {
		return false
	}
	for _, fact := range f.calls {
		if fact.Caller == caller && fact.Callee == callee && fact.CallLine == line && fact.CallCol == col &&
			fact.CallSiteID == siteID && fact.OccurrenceID == occurrenceID && fact.BaseComplete {
			return true
		}
	}
	return false
}

// Reset releases the current file's derived fact slices for reuse.
func (c *FlowFactBuilder) Reset() {
	if c == nil {
		return
	}
	c.Calls = c.Calls[:0]
	c.Assignments = c.Assignments[:0]
	c.Returns = c.Returns[:0]
	c.Collected = false
	c.callIndex = nil
	c.baseCalls = nil
}

// BeginCollection starts an extractor-owned fact collection pass.
func (c *FlowFactBuilder) BeginCollection() {
	if c == nil {
		return
	}
	c.Reset()
	c.Collected = true
}

// AddCall records a call fact during an extractor-owned collection pass.
func (c *FlowFactBuilder) AddCall(fact CallFact) {
	if c == nil || !c.Collected {
		return
	}
	if c.callIndex == nil {
		c.callIndex = make(map[string]int)
		for index := range c.Calls {
			c.callIndex[callFactIdentityKey(c.Calls[index])] = index
		}
	}
	key := callFactIdentityKey(fact)
	if index, ok := c.callIndex[key]; ok {
		mergeCallFact(&c.Calls[index], fact)
		c.refreshBaseCall(index)
		return
	}
	c.callIndex[key] = len(c.Calls)
	c.Calls = append(c.Calls, fact)
	c.refreshBaseCall(len(c.Calls) - 1)
}

// mergeCallFact combines partial observations recorded for one call site.
func mergeCallFact(dst *CallFact, src CallFact) {
	if dst == nil {
		return
	}
	if dst.CalleeNode.Name == "" && dst.CalleeNode.ID == "" {
		dst.CalleeNode = src.CalleeNode
	}
	if dst.ArgCount == nil {
		dst.ArgCount = src.ArgCount
	}
	if dst.CallSiteID == "" {
		dst.CallSiteID = src.CallSiteID
	}
	if dst.OccurrenceID == "" {
		dst.OccurrenceID = src.OccurrenceID
	}
	if dst.CallClassification == (TargetClassification{}) {
		dst.CallClassification = src.CallClassification
	}
	dst.BaseComplete = dst.BaseComplete && src.BaseComplete
	dst.Arguments = appendUniqueStrings(dst.Arguments, src.Arguments...)
	if src.ReceiverContentValues != nil {
		if dst.ReceiverContentValues == nil {
			dst.ReceiverContentValues = append([]string{}, src.ReceiverContentValues...)
		} else {
			dst.ReceiverContentValues = appendUniqueStrings(dst.ReceiverContentValues, src.ReceiverContentValues...)
		}
	}
	dst.ResultTargets = appendUniqueStrings(dst.ResultTargets, src.ResultTargets...)
	dst.ArgumentFacts = appendUniqueArgumentFacts(dst.ArgumentFacts, src.ArgumentFacts...)
	dst.ResultFacts = appendUniqueResultFacts(dst.ResultFacts, src.ResultFacts...)
	if dst.Semantic.Category == "" {
		dst.Semantic = src.Semantic
	}
}

// AddAssignment records a direct assignment fact during collection.
func (c *FlowFactBuilder) AddAssignment(fact AssignmentFact) {
	if c == nil || !c.Collected {
		return
	}
	c.Assignments = append(c.Assignments, fact)
}

// AddReturn records a direct return fact during collection.
func (c *FlowFactBuilder) AddReturn(fact ReturnFact) {
	if c == nil || !c.Collected {
		return
	}
	c.Returns = append(c.Returns, fact)
}

// Rebuild derives reusable facts from the current extraction edges.
func (c *FlowFactBuilder) Rebuild(edges []*Edge) {
	if c == nil || c.Collected {
		return
	}
	c.Reset()
	c.callIndex = make(map[string]int)
	c.baseCalls = nil
	// Build calls first so argument/result order cannot replace a completed fact.
	for _, edge := range edges {
		if edge == nil || edge.Kind != EdgeCalls {
			continue
		}
		idx := c.ensureCall(c.callIndex, edge.To, edge)
		c.Calls[idx].Caller = edge.From
		c.Calls[idx].ArgCount = edge.ArgCount
	}
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		switch edge.Kind {
		case EdgeArgOf:
			idx := c.ensureCall(c.callIndex, edge.To, edge)
			c.Calls[idx].Arguments = appendUnique(c.Calls[idx].Arguments, edge.From)
			c.Calls[idx].ArgumentFacts = append(c.Calls[idx].ArgumentFacts, CallArgumentFact{Source: edge.From})
		case EdgeReturnsTo:
			idx := c.ensureCall(c.callIndex, edge.From, edge)
			c.Calls[idx].ResultTargets = appendUnique(c.Calls[idx].ResultTargets, edge.To)
			c.Calls[idx].ResultFacts = append(c.Calls[idx].ResultFacts, CallResultFact{Target: edge.To})
			c.Returns = append(c.Returns, ReturnFact{Source: edge.From, Target: edge.To, Line: edge.Line, SourceCol: edge.SourceCol})
		case EdgeValueFlow:
			c.Assignments = append(c.Assignments, AssignmentFact{Source: edge.From, Target: edge.To, Line: edge.Line, SourceCol: edge.SourceCol})
		}
	}
}

// refreshBaseCall updates the constant-time lookup used by FullValueFlow.
func (c *FlowFactBuilder) refreshBaseCall(index int) {
	if c == nil || index < 0 || index >= len(c.Calls) {
		return
	}
	if c.baseCalls == nil {
		c.baseCalls = make(map[string]struct{})
	}
	fact := c.Calls[index]
	key := callFactIdentityKey(fact)
	if fact.BaseComplete {
		c.baseCalls[key] = struct{}{}
		return
	}
	delete(c.baseCalls, key)
}

// ensureCall preserves exact file, position, and occurrence evidence when rebuilding facts.
func (c *FlowFactBuilder) ensureCall(index map[string]int, callee string, edge *Edge) int {
	site, _ := edge.Meta[MetaCallSiteID].(string)
	occurrence, _ := edge.Meta[MetaOccurrenceID].(string)
	key := edge.SourceFile + "\x00" + callFactIdentityKey(CallFact{
		Callee: callee, CallLine: edge.Line, CallCol: edge.SourceCol, CallSiteID: site, OccurrenceID: occurrence})
	if idx, ok := index[key]; ok {
		return idx
	}
	idx := len(c.Calls)
	index[key] = idx
	c.Calls = append(c.Calls, CallFact{Callee: callee, CallLine: edge.Line, CallCol: edge.SourceCol, CallSiteID: site, OccurrenceID: occurrence})
	return idx
}

// flowFactKey builds the stable lookup key for a call fact.
func flowFactKey(callee string, line int) string {
	return callee + "\x00" + strconv.Itoa(line)
}

// callFactKey builds the exact lookup key for a caller/callee call site.
func callFactKey(caller, callee string, line, col int) string {
	return caller + "\x00" + flowFactKey(callee, line) + "\x00" + strconv.Itoa(col)
}

// callFactIdentityKey keeps nested source occurrences separate while preserving legacy facts without occurrence metadata.
func callFactIdentityKey(fact CallFact) string {
	return callFactKey(fact.Caller, fact.Callee, fact.CallLine, fact.CallCol) + "\x00" + fact.CallSiteID + "\x00" + fact.OccurrenceID
}

// appendUnique adds a string only when it is not already present.
func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

// appendUniqueStrings appends multiple string values without duplicates.
func appendUniqueStrings(values []string, additions ...string) []string {
	for _, value := range additions {
		values = appendUnique(values, value)
	}
	return values
}

// appendUniqueArgumentFacts appends facts keyed by source, position, and keyword name.
func appendUniqueArgumentFacts(values []CallArgumentFact, additions ...CallArgumentFact) []CallArgumentFact {
	for _, addition := range additions {
		found := false
		for _, value := range values {
			if value.Source == addition.Source && value.Position == addition.Position && dataflowMetaValue(value.Meta, MetaArgumentName) == dataflowMetaValue(addition.Meta, MetaArgumentName) {
				found = true
				break
			}
		}
		if !found {
			values = append(values, addition)
		}
	}
	return values
}

// appendUniqueResultFacts appends facts keyed by source, target, and position.
func appendUniqueResultFacts(values []CallResultFact, additions ...CallResultFact) []CallResultFact {
	for _, addition := range additions {
		found := false
		for _, value := range values {
			if value.Source == addition.Source && value.Target == addition.Target && value.Position == addition.Position {
				found = true
				break
			}
		}
		if !found {
			values = append(values, addition)
		}
	}
	return values
}
