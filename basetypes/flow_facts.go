package basetypes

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

// DataflowFactFromEdge extracts only metadata required to rebuild a final edge.
func DataflowFactFromEdge(edge *Edge) DataflowFact {
	fact := DataflowFact{}
	if edge == nil {
		return fact
	}
	fact.Kind, fact.SourceKey, fact.TargetID = edge.Kind, edge.From, edge.To
	fact.SourceFile, fact.Line, fact.ArgCount = edge.SourceFile, edge.Line, cloneArityRange(edge.ArgCount)
	fact.Origin = edge.Origin
	fact.TargetModuleClass, fact.ResolutionState = edge.TargetModuleClass, edge.ResolutionState
	fact.TargetRelation, fact.ResolutionEvidence, fact.BoundaryKind = edge.TargetRelation, edge.ResolutionEvidence, edge.BoundaryKind
	fact.Vias = NormalizeVias(edge.Vias)
	if edge.Meta == nil {
		return fact
	}
	fact.ArgIndex = metaInt(edge.Meta[MetaArgIndex])
	_, fact.HasArgIndex = edge.Meta[MetaArgIndex]
	fact.ArgPosition = metaInt(edge.Meta[MetaArgPosition])
	_, fact.HasArgPosition = edge.Meta[MetaArgPosition]
	fact.ReturnIndex = metaInt(edge.Meta[MetaReturnPosition])
	_, fact.HasReturnIndex = edge.Meta[MetaReturnPosition]
	fact.SemanticSource, _ = edge.Meta[MetaSemanticSource].(string)
	fact.SemanticCategory, _ = edge.Meta[MetaSemanticCategory].(string)
	fact.QueryKey, _ = edge.Meta[MetaQueryKey].(string)
	fact.BindingVar, _ = edge.Meta[MetaBindingVar].(string)
	fact.Helper, _ = edge.Meta[MetaHelper].(string)
	fact.CalleeTarget, _ = edge.Meta[MetaCalleeTarget].(string)
	fact.SemanticType, _ = edge.Meta[MetaSemanticType].(string)
	fact.Mode, _ = edge.Meta[MetaMode].(string)
	fact.Dispatch, _ = edge.Meta[MetaDispatch].(string)
	fact.Binding, _ = edge.Meta[MetaBinding].(string)
	fact.RefContext, _ = edge.Meta[MetaRefContext].(string)
	fact.ReturnUsage, _ = edge.Meta[MetaReturnUsage].(string)
	fact.ReturnsToCall, _ = edge.Meta[MetaReturnsToCall].(bool)
	fact.ReceiverType, _ = edge.Meta[MetaReceiverType].(string)
	fact.ReceiverEvidence, _ = edge.Meta[MetaReceiverEvidence].(string)
	if fact.ReceiverEvidence == "" {
		fact.ReceiverEvidence = canonicalReceiverEvidenceFromLegacy(edge.Meta[MetaReceiverTypeSource])
	}
	fact.ReceiverTypeSource, _ = edge.Meta[MetaReceiverTypeSource].(string)
	return fact
}

func metaInt(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int8:
		return int(typed)
	case int16:
		return int(typed)
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case uint:
		return int(typed)
	case uint8:
		return int(typed)
	case uint16:
		return int(typed)
	case uint32:
		return int(typed)
	case uint64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return 0
	}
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

// Returns a copy of the collected return facts.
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
