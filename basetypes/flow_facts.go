package basetypes

import "slices"

// DataflowFact is a compact parser-owned relation whose source is unresolved.
// It contains the semantic projection needed to reconstruct a canonical Edge,
// without retaining a full Edge or arbitrary metadata map.
type DataflowFact struct {
	Kind                      EdgeKind
	SourceKey                 string
	UnresolvedSource          *ToNode
	TargetID                  string
	UnresolvedTarget          *ToNode
	SourceFile                string
	Line                      int
	SourceCol                 int // One-based UTF-8 byte column; zero means unknown.
	ArgIndex                  int
	HasArgIndex               bool
	ReturnIndex               int
	HasReturnIndex            bool
	ArgCount                  *ArityRange
	Origin                    string
	TargetModuleClass         ModuleClass
	ResolutionState           ResolutionState
	TargetRelation            TargetRelation
	ResolutionEvidence        ResolutionEvidence
	CallBoundaryKind          CallBoundaryKind
	Vias                      []string
	SemanticSource            string
	SemanticCategory          string
	QueryKey                  string
	BindingVar                string
	Helper                    string
	CalleeTarget              string
	CallerCallable            string
	CallSiteID                string
	OccurrenceID              string
	OccurrenceOrdinal         int
	SemanticType              string
	Mode                      string
	Dispatch                  string
	Binding                   string
	RefContext                string
	ReturnUsage               string
	ReturnsToCall             bool
	CallResultAwaited         bool
	HasCallResultAwaited      bool
	CallResultSucceeded       bool
	HasCallResultSucceeded    bool
	InlineCallResult          bool
	ReceiverType              string
	CallReceiverValues        []string
	CallReceiverContentValues []string
	CallReceiverMode          string
	ReceiverEvidence          string
	ReceiverCallSite          string
	ReceiverFieldPath         string
	MemoryLocation            string
	FieldPath                 string
	ContainerKey              string
	ContainerKeyState         string
	ValueAccess               string
	ValueProof                string
	ValueAssumption           string
	Candidate                 bool
	AsyncCallbackInvocation   bool
	AsyncCallbackTarget       string
}

// DataflowFactFromEdge extracts only metadata required to rebuild a final edge.
func DataflowFactFromEdge(edge *Edge) DataflowFact {
	fact := DataflowFact{}
	if edge == nil {
		return fact
	}
	fact.Kind, fact.SourceKey, fact.TargetID = edge.Kind, edge.From, edge.To
	if edge.UnresolvedSource != nil && edge.UnresolvedSource.ID == edge.From {
		fact.UnresolvedSource = edge.UnresolvedSource.Clone()
	}
	if target, unresolved := edge.UnresolvedTargetInfo(); unresolved {
		fact.UnresolvedTarget = target.Clone()
	}
	fact.SourceFile, fact.Line, fact.SourceCol, fact.ArgCount = edge.SourceFile, edge.Line, edge.SourceCol, cloneArityRange(edge.ArgCount)
	fact.Origin = edge.Origin
	fact.TargetModuleClass, fact.ResolutionState = edge.TargetModuleClass, edge.ResolutionState
	fact.TargetRelation, fact.ResolutionEvidence, fact.CallBoundaryKind = edge.TargetRelation, edge.ResolutionEvidence, edge.CallBoundaryKind
	fact.Vias = NormalizeVias(edge.Vias)
	if edge.Meta == nil {
		return fact
	}
	fact.ArgIndex = metaInt(edge.Meta[MetaArgIndex])
	_, fact.HasArgIndex = edge.Meta[MetaArgIndex]
	fact.ReturnIndex = metaInt(edge.Meta[MetaReturnPosition])
	_, fact.HasReturnIndex = edge.Meta[MetaReturnPosition]
	fact.SemanticSource, _ = edge.Meta[MetaSemanticSource].(string)
	fact.SemanticCategory, _ = edge.Meta[MetaSemanticCategory].(string)
	fact.QueryKey, _ = edge.Meta[MetaQueryKey].(string)
	fact.BindingVar, _ = edge.Meta[MetaBindingVar].(string)
	fact.Helper, _ = edge.Meta[MetaHelper].(string)
	fact.CalleeTarget, _ = edge.Meta[MetaCalleeTarget].(string)
	fact.CallerCallable, _ = edge.Meta[MetaCallerCallable].(string)
	fact.CallSiteID, _ = edge.Meta[MetaCallSiteID].(string)
	fact.OccurrenceID, _ = edge.Meta[MetaOccurrenceID].(string)
	fact.OccurrenceOrdinal = metaInt(edge.Meta[MetaOccurrenceOrdinal])
	fact.SemanticType, _ = edge.Meta[MetaSemanticType].(string)
	fact.Mode, _ = edge.Meta[MetaMode].(string)
	fact.Dispatch, _ = edge.Meta[MetaDispatch].(string)
	fact.Binding, _ = edge.Meta[MetaBinding].(string)
	fact.RefContext, _ = edge.Meta[MetaRefContext].(string)
	fact.ReturnUsage, _ = edge.Meta[MetaReturnUsage].(string)
	fact.ReturnsToCall, _ = edge.Meta[MetaReturnsToCall].(bool)
	fact.CallResultAwaited, fact.HasCallResultAwaited = edge.Meta[MetaCallResultAwaited].(bool)
	fact.CallResultSucceeded, fact.HasCallResultSucceeded = edge.Meta[MetaCallResultSucceeded].(bool)
	fact.InlineCallResult, _ = edge.Meta[MetaInlineCallResult].(bool)
	fact.ReceiverType, _ = edge.Meta[MetaReceiverType].(string)
	fact.CallReceiverValues = CallReceiverValues(edge.Meta)
	if _, present := edge.Meta[MetaCallReceiverContentValues]; present {
		fact.CallReceiverContentValues = append([]string{}, CallReceiverContentValues(edge.Meta)...)
	}
	fact.CallReceiverMode, _ = edge.Meta[MetaCallReceiverMode].(string)
	fact.ReceiverEvidence, _ = edge.Meta[MetaReceiverEvidence].(string)
	fact.ReceiverCallSite, _ = edge.Meta[MetaReceiverCallSite].(string)
	fact.ReceiverFieldPath, _ = edge.Meta[MetaReceiverFieldPath].(string)
	fact.MemoryLocation, _ = edge.Meta[MetaMemoryLocation].(string)
	fact.FieldPath, _ = edge.Meta[MetaFieldPath].(string)
	fact.ContainerKey, _ = edge.Meta[MetaContainerKey].(string)
	fact.ContainerKeyState, _ = edge.Meta[MetaContainerKeyState].(string)
	fact.ValueAccess, _ = edge.Meta[MetaValueAccess].(string)
	fact.ValueProof, _ = edge.Meta[MetaValueProof].(string)
	fact.ValueAssumption, _ = edge.Meta[MetaValueAssumption].(string)
	fact.Candidate, _ = edge.Meta[MetaCandidate].(bool)
	fact.AsyncCallbackInvocation, _ = edge.Meta[MetaAsyncCallbackInvocation].(bool)
	fact.AsyncCallbackTarget, _ = edge.Meta[MetaAsyncCallbackTarget].(string)
	if fact.ReceiverEvidence == "" {
		fact.ReceiverEvidence = ReceiverEvidenceNone
	}
	return fact
}

// UnresolvedSourceInfo reads the provisional identity retained by the parser.
func (fact DataflowFact) UnresolvedSourceInfo() (ToNode, bool) {
	return unresolvedSourceInfo(fact.SourceKey, fact.UnresolvedSource)
}

// RescopeSource rewrites a pending identity without deriving fields from a compact ID.
func (fact *DataflowFact) RescopeSource(scopeID string) {
	oldID := fact.SourceKey
	if fact.UnresolvedSource != nil {
		edge := Edge{From: fact.SourceKey, UnresolvedSource: fact.UnresolvedSource}
		edge.RescopeVirtualSource(scopeID)
		fact.SourceKey, fact.UnresolvedSource = edge.From, edge.UnresolvedSource
	} else if id := RescopeToNodeID(oldID, scopeID); id != "" {
		fact.SourceKey = id
	}
	if fact.CalleeTarget == oldID {
		fact.CalleeTarget = fact.SourceKey
	}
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
	fact.UnresolvedSource = fact.UnresolvedSource.Clone()
	fact.ArgCount = cloneArityRange(fact.ArgCount)
	fact.UnresolvedTarget = fact.UnresolvedTarget.Clone()
	fact.Vias = append([]string(nil), fact.Vias...)
	fact.CallReceiverValues = append([]string(nil), fact.CallReceiverValues...)
	fact.CallReceiverContentValues = slices.Clone(fact.CallReceiverContentValues)
	return fact
}

// ToEdge materializes a resolver-owned edge after SourceKey is resolved.
// Language extractors must construct their edges through NodeEmitter.Edge.
func (fact DataflowFact) ToEdge(from string) *Edge {
	meta := make(map[string]any)
	if fact.AsyncCallbackTarget != "" {
		meta[MetaAsyncCallbackTarget] = fact.AsyncCallbackTarget
	}
	if fact.AsyncCallbackInvocation {
		meta[MetaAsyncCallbackInvocation] = true
	}
	if len(fact.CallReceiverValues) > 0 {
		meta[MetaCallReceiverValues] = append([]string(nil), fact.CallReceiverValues...)
	}
	if fact.CallReceiverContentValues != nil {
		meta[MetaCallReceiverContentValues] = slices.Clone(fact.CallReceiverContentValues)
	}
	for key, value := range map[string]string{
		MetaMemoryLocation: fact.MemoryLocation, MetaFieldPath: fact.FieldPath,
		MetaContainerKey: fact.ContainerKey, MetaContainerKeyState: fact.ContainerKeyState,
		MetaValueAccess: fact.ValueAccess, MetaValueProof: fact.ValueProof, MetaValueAssumption: fact.ValueAssumption,
	} {
		if value != "" {
			meta[key] = value
		}
	}
	if fact.Candidate {
		meta[MetaCandidate] = true
	}
	if fact.HasArgIndex || fact.ArgIndex != 0 {
		meta[MetaArgIndex] = fact.ArgIndex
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
	if fact.CallerCallable != "" {
		meta[MetaCallerCallable] = fact.CallerCallable
	}
	if fact.CallSiteID != "" {
		meta[MetaCallSiteID] = fact.CallSiteID
	}
	if fact.OccurrenceID != "" {
		meta[MetaOccurrenceID] = fact.OccurrenceID
		meta[MetaOccurrenceOrdinal] = fact.OccurrenceOrdinal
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
	if fact.HasCallResultAwaited {
		meta[MetaCallResultAwaited] = fact.CallResultAwaited
	}
	if fact.HasCallResultSucceeded {
		meta[MetaCallResultSucceeded] = fact.CallResultSucceeded
	}
	if fact.InlineCallResult {
		meta[MetaInlineCallResult] = true
	}
	if fact.CallReceiverMode != "" {
		meta[MetaCallReceiverMode] = fact.CallReceiverMode
	}
	if fact.ReceiverType != "" {
		meta[MetaReceiverType] = fact.ReceiverType
		meta[MetaReceiverEvidence] = canonicalReceiverEvidence(fact.ReceiverEvidence)
	}
	if fact.ReceiverCallSite != "" {
		meta[MetaReceiverCallSite] = fact.ReceiverCallSite
		meta[MetaReceiverFieldPath] = fact.ReceiverFieldPath
	}
	if len(meta) == 0 {
		meta = nil
	}
	edge := &Edge{
		From: from, To: fact.TargetID, Kind: fact.Kind, SourceFile: fact.SourceFile,
		UnresolvedTarget: fact.UnresolvedTarget.Clone(),
		Line:             fact.Line, SourceCol: fact.SourceCol, ArgCount: cloneArityRange(fact.ArgCount), Origin: fact.Origin,
		TargetModuleClass: fact.TargetModuleClass, ResolutionState: fact.ResolutionState,
		TargetRelation: fact.TargetRelation, ResolutionEvidence: fact.ResolutionEvidence, CallBoundaryKind: fact.CallBoundaryKind,
		Vias: append([]string(nil), fact.Vias...), Meta: meta,
	}
	if from == fact.SourceKey && fact.UnresolvedSource != nil && fact.UnresolvedSource.ID == from {
		edge.UnresolvedSource = fact.UnresolvedSource.Clone()
	}
	EnsureCallSiteIdentity(edge)
	return edge
}

// CallFact stores the materialized call relationships for one source file.
type CallFact struct {
	Caller                string
	Callee                string
	CallSiteID            string
	OccurrenceID          string
	CalleeNode            ToNode
	ArgCount              *ArityRange
	CallClassification    TargetClassification
	Arguments             []string
	ReceiverContentValues []string
	ResultTargets         []string
	ArgumentFacts         []CallArgumentFact
	ResultFacts           []CallResultFact
	CallLine              int
	CallCol               int
	BaseComplete          bool
	Semantic              FlowSemanticFact
}

// FlowSemanticFact stores optional call classification metadata.
type FlowSemanticFact struct {
	Category string
	Helper   string
	QueryKey string
}

// CallArgumentFact stores one call argument and its one-based argument position.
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
	Source    string
	Target    string
	Line      int
	SourceCol int // One-based UTF-8 byte column; zero means unknown.
	Meta      map[string]any
}

// ReturnFact stores a function return relationship.
type ReturnFact struct {
	Source    string
	Target    string
	Line      int
	SourceCol int // One-based UTF-8 byte column; zero means unknown.
	Position  int
	Kind      EdgeKind
	Meta      map[string]any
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
	for _, fact := range f.calls {
		if fact.Caller == caller && fact.Callee == callee && fact.CallLine == line && fact.BaseComplete {
			return true
		}
	}
	return false
}

func cloneCallFacts(in []CallFact) []CallFact {
	if in == nil {
		return nil
	}
	out := make([]CallFact, len(in))
	for index, fact := range in {
		out[index] = fact
		out[index].ArgCount = cloneArityRange(fact.ArgCount)
		out[index].Arguments = append([]string(nil), fact.Arguments...)
		out[index].ReceiverContentValues = slices.Clone(fact.ReceiverContentValues)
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
