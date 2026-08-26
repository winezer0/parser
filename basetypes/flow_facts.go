package basetypes

import "strconv"

// DataflowFact is a compact parser-owned relation whose source is unresolved.
// It contains the semantic projection needed to reconstruct a canonical Edge,
// without retaining a full Edge or arbitrary metadata map.
type DataflowFact struct {
	Kind               EdgeKind
	SourceKey          string
	TargetID           string
	SourceFile         string
	Line               int
	ArgIndex           int
	HasArgIndex        bool
	ArgPosition        int
	HasArgPosition     bool
	ReturnIndex        int
	HasReturnIndex     bool
	ArgCount           *ArityRange
	Origin             string
	TargetModuleClass  ModuleClass
	ResolutionState    ResolutionState
	TargetRelation     TargetRelation
	ResolutionEvidence ResolutionEvidence
	BoundaryKind       CallBoundaryKind
	Vias               []string
	SemanticSource     string
	SemanticCategory   string
	QueryKey           string
	BindingVar         string
	Helper             string
	CalleeTarget       string
	SemanticType       string
	Mode               string
	Dispatch           string
	Binding            string
	RefContext         string
	ReturnUsage        string
	ReturnsToCall      bool
	ReceiverType       string
	ReceiverEvidence   string
	// ReceiverTypeSource is deprecated and retained for source compatibility.
	ReceiverTypeSource string
}

// CloneDataflowFact copies a fact without retaining mutable slices or arity storage.
func CloneDataflowFact(fact DataflowFact) DataflowFact {
	fact.ArgCount = cloneArityRange(fact.ArgCount)
	fact.Vias = append([]string(nil), fact.Vias...)
	return fact
}

// ToEdge reconstructs the semantic edge after the resolver proves SourceKey.
// The returned edge is not persisted until its source is replaced by a
// canonical node ID.
func (fact DataflowFact) ToEdge(from string) *Edge {
	meta := make(map[string]any)
	if fact.HasArgIndex || fact.ArgIndex != 0 {
		meta[MetaArgIndex] = fact.ArgIndex
	}
	if fact.HasArgPosition || fact.ArgPosition != 0 {
		meta[MetaArgPosition] = fact.ArgPosition
	}
	if fact.HasReturnIndex || fact.ReturnIndex != 0 {
		meta[MetaReturnPosition] = fact.ReturnIndex
	}
	if fact.SemanticSource != "" {
		meta[MetaSemanticSource] = fact.SemanticSource
	}
	if fact.SemanticCategory != "" {
		meta[MetaSemanticCategory] = fact.SemanticCategory
	}
	if fact.QueryKey != "" {
		meta[MetaQueryKey] = fact.QueryKey
	}
	if fact.BindingVar != "" {
		meta[MetaBindingVar] = fact.BindingVar
	}
	if fact.Helper != "" {
		meta[MetaHelper] = fact.Helper
	}
	if fact.CalleeTarget != "" {
		meta[MetaCalleeTarget] = fact.CalleeTarget
	}
	if fact.SemanticType != "" {
		meta[MetaSemanticType] = fact.SemanticType
	}
	if fact.Mode != "" {
		meta[MetaMode] = fact.Mode
	}
	if fact.Dispatch != "" {
		meta[MetaDispatch] = fact.Dispatch
	}
	if fact.Binding != "" {
		meta[MetaBinding] = fact.Binding
	}
	if fact.RefContext != "" {
		meta[MetaRefContext] = fact.RefContext
	}
	if fact.ReturnUsage != "" {
		meta[MetaReturnUsage] = fact.ReturnUsage
	}
	if fact.ReturnsToCall {
		meta[MetaReturnsToCall] = true
	}
	if fact.ReceiverType != "" {
		meta[MetaReceiverType] = fact.ReceiverType
		evidence := fact.ReceiverEvidence
		if evidence == "" {
			evidence = fact.ReceiverTypeSource
		}
		meta[MetaReceiverEvidence] = canonicalReceiverEvidence(evidence)
	}
	if len(meta) == 0 {
		meta = nil
	}
	return &Edge{
		From: from, To: fact.TargetID, Kind: fact.Kind, SourceFile: fact.SourceFile,
		Line: fact.Line, ArgCount: cloneArityRange(fact.ArgCount), Origin: fact.Origin,
		TargetModuleClass: fact.TargetModuleClass, ResolutionState: fact.ResolutionState,
		TargetRelation: fact.TargetRelation, ResolutionEvidence: fact.ResolutionEvidence, BoundaryKind: fact.BoundaryKind,
		Vias: append([]string(nil), fact.Vias...), Meta: meta,
	}
}

// CallFact stores the materialized call relationships for one source file.
type CallFact struct {
	Caller             string
	Callee             string
	CalleeNode         ToNode
	CallClassification TargetClassification
	Arguments          []string
	ResultTargets      []string
	ArgumentFacts      []CallArgumentFact
	ResultFacts        []CallResultFact
	CallLine           int
	BaseComplete       bool
	Semantic           FlowSemanticFact
}

// FlowSemanticFact stores optional call classification metadata.
type FlowSemanticFact struct {
	Category string
	Helper   string
	QueryKey string
}

// CallArgumentFact stores one call argument and its stable argument position.
type CallArgumentFact struct {
	Source   string
	Position int
	Meta     map[string]any
}

// CallResultFact stores one call result target and its stable result position.
type CallResultFact struct {
	Source   string
	Target   string
	Position int
	Meta     map[string]any
}

// AssignmentFact stores a direct value assignment relationship.
type AssignmentFact struct {
	Source string
	Target string
	Line   int
	Meta   map[string]any
}

// ReturnFact stores a function return relationship.
type ReturnFact struct {
	Source   string
	Target   string
	Line     int
	Position int
	Kind     EdgeKind
	Meta     map[string]any
}

// FlowFactBuilder stores mutable, single-file flow facts during stage execution.
type FlowFactBuilder struct {
	Calls       []CallFact
	Assignments []AssignmentFact
	Returns     []ReturnFact
	Collected   bool
	callIndex   map[string]int
	baseCalls   map[string]struct{}
}

// FlowFacts is the immutable flow-fact snapshot published by FileFactIndex.
type FlowFacts struct {
	calls       []CallFact
	assignments []AssignmentFact
	returns     []ReturnFact
	collected   bool
	baseCalls   map[string]struct{}
}

// Snapshot freezes the currently collected flow facts for read-only consumers.
func (c *FlowFactBuilder) Snapshot() *FlowFacts {
	if c == nil {
		return nil
	}
	return &FlowFacts{
		calls:       cloneCallFacts(c.Calls),
		assignments: cloneAssignmentFacts(c.Assignments),
		returns:     cloneReturnFacts(c.Returns),
		collected:   c.Collected,
		baseCalls:   cloneStringSet(c.baseCalls),
	}
}

// Calls returns a copy of the collected call facts.
func (f *FlowFacts) Calls() []CallFact {
	if f == nil {
		return nil
	}
	return cloneCallFacts(f.calls)
}

// Assignments returns a copy of the collected assignment facts.
func (f *FlowFacts) Assignments() []AssignmentFact {
	if f == nil {
		return nil
	}
	return cloneAssignmentFacts(f.assignments)
}

// Returns returns a copy of the collected return facts.
func (f *FlowFacts) Returns() []ReturnFact {
	if f == nil {
		return nil
	}
	return cloneReturnFacts(f.returns)
}

// Collected reports whether the source facts were completely collected.
func (f *FlowFacts) Collected() bool {
	return f != nil && f.collected
}

// HasBaseCompleteCall reports whether BaseValueFlow fully materialized a call.
func (f *FlowFacts) HasBaseCompleteCall(caller, callee string, line int) bool {
	if f == nil || !f.collected {
		return false
	}
	_, ok := f.baseCalls[callFactKey(caller, callee, line)]
	return ok
}

func cloneCallFacts(in []CallFact) []CallFact {
	if in == nil {
		return nil
	}
	out := make([]CallFact, len(in))
	for index, fact := range in {
		out[index] = fact
		out[index].Arguments = append([]string(nil), fact.Arguments...)
		out[index].ResultTargets = append([]string(nil), fact.ResultTargets...)
		out[index].ArgumentFacts = append([]CallArgumentFact(nil), fact.ArgumentFacts...)
		out[index].ResultFacts = append([]CallResultFact(nil), fact.ResultFacts...)
		for argumentIndex := range out[index].ArgumentFacts {
			out[index].ArgumentFacts[argumentIndex].Meta = cloneFactMeta(fact.ArgumentFacts[argumentIndex].Meta)
		}
		for resultIndex := range out[index].ResultFacts {
			out[index].ResultFacts[resultIndex].Meta = cloneFactMeta(fact.ResultFacts[resultIndex].Meta)
		}
	}
	return out
}

func cloneAssignmentFacts(in []AssignmentFact) []AssignmentFact {
	if in == nil {
		return nil
	}
	out := make([]AssignmentFact, len(in))
	for index, fact := range in {
		out[index] = fact
		out[index].Meta = cloneFactMeta(fact.Meta)
	}
	return out
}

func cloneReturnFacts(in []ReturnFact) []ReturnFact {
	if in == nil {
		return nil
	}
	out := make([]ReturnFact, len(in))
	for index, fact := range in {
		out[index] = fact
		out[index].Meta = cloneFactMeta(fact.Meta)
	}
	return out
}

func cloneFactMeta(meta map[string]any) map[string]any {
	if meta == nil {
		return nil
	}
	clone := make(map[string]any, len(meta))
	for key, value := range meta {
		clone[key] = value
	}
	return clone
}

func cloneStringSet(input map[string]struct{}) map[string]struct{} {
	if input == nil {
		return nil
	}
	clone := make(map[string]struct{}, len(input))
	for key := range input {
		clone[key] = struct{}{}
	}
	return clone
}

// HasBaseCompleteCall reports whether BaseValueFlow fully materialized a call.
func (c *FlowFactBuilder) HasBaseCompleteCall(caller, callee string, line int) bool {
	if c == nil || !c.Collected {
		return false
	}
	if c.baseCalls != nil {
		_, ok := c.baseCalls[callFactKey(caller, callee, line)]
		return ok
	}
	for _, fact := range c.Calls {
		if fact.Caller == caller && fact.Callee == callee && fact.CallLine == line && fact.BaseComplete {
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
			c.callIndex[callFactKey(c.Calls[index].Caller, c.Calls[index].Callee, c.Calls[index].CallLine)] = index
		}
	}
	key := callFactKey(fact.Caller, fact.Callee, fact.CallLine)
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
	if dst.CallClassification == (TargetClassification{}) {
		dst.CallClassification = src.CallClassification
	}
	dst.BaseComplete = dst.BaseComplete && src.BaseComplete
	dst.Arguments = appendUniqueStrings(dst.Arguments, src.Arguments...)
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
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		switch edge.Kind {
		case EdgeCalls:
			key := flowFactKey(edge.To, edge.Line)
			c.callIndex[key] = len(c.Calls)
			c.Calls = append(c.Calls, CallFact{Caller: edge.From, Callee: edge.To, CallLine: edge.Line})
		case EdgeArgOf:
			idx := c.ensureCall(c.callIndex, edge.To, edge.Line)
			c.Calls[idx].Arguments = appendUnique(c.Calls[idx].Arguments, edge.From)
			c.Calls[idx].ArgumentFacts = append(c.Calls[idx].ArgumentFacts, CallArgumentFact{Source: edge.From})
		case EdgeReturnsTo:
			idx := c.ensureCall(c.callIndex, edge.From, edge.Line)
			c.Calls[idx].ResultTargets = appendUnique(c.Calls[idx].ResultTargets, edge.To)
			c.Calls[idx].ResultFacts = append(c.Calls[idx].ResultFacts, CallResultFact{Target: edge.To})
			c.Returns = append(c.Returns, ReturnFact{Source: edge.From, Target: edge.To, Line: edge.Line})
		case EdgeValueFlow:
			c.Assignments = append(c.Assignments, AssignmentFact{Source: edge.From, Target: edge.To, Line: edge.Line})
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
	key := callFactKey(fact.Caller, fact.Callee, fact.CallLine)
	if fact.BaseComplete {
		c.baseCalls[key] = struct{}{}
		return
	}
	delete(c.baseCalls, key)
}

// ensureCall returns the call fact for a callee and source line, creating it when needed.
func (c *FlowFactBuilder) ensureCall(index map[string]int, callee string, line int) int {
	key := flowFactKey(callee, line)
	if idx, ok := index[key]; ok {
		return idx
	}
	idx := len(c.Calls)
	index[key] = idx
	c.Calls = append(c.Calls, CallFact{Callee: callee, CallLine: line})
	return idx
}

// flowFactKey builds the stable lookup key for a call fact.
func flowFactKey(callee string, line int) string {
	return callee + "\x00" + strconv.Itoa(line)
}

// callFactKey builds the exact lookup key for a caller/callee call site.
func callFactKey(caller, callee string, line int) string {
	return caller + "\x00" + flowFactKey(callee, line)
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

// appendUniqueArgumentFacts appends facts keyed by source and position.
func appendUniqueArgumentFacts(values []CallArgumentFact, additions ...CallArgumentFact) []CallArgumentFact {
	for _, addition := range additions {
		found := false
		for _, value := range values {
			if value.Source == addition.Source && value.Position == addition.Position {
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
