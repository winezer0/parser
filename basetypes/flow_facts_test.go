package basetypes

import "testing"

// TestSucceededResultFactRoundTrip preserves explicit success, failure, and missing projection evidence.
func TestSucceededResultFactRoundTrip(t *testing.T) {
	for _, test := range []struct {
		name    string
		value   any
		present bool
	}{
		{"success", true, true}, {"pending", false, true}, {"absent", nil, false}, {"invalid", "true", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			edge := &Edge{Kind: EdgeReturnsTo, Meta: map[string]any{}}
			if test.value != nil {
				edge.Meta[MetaCallResultSucceeded] = test.value
			}
			fact := CloneDataflowFact(DataflowFactFromEdge(edge))
			value, present := fact.ToEdge("callee").Meta[MetaCallResultSucceeded]
			if present != test.present || (present && value != test.value) {
				t.Fatalf("success evidence = %v/%t, want %v/%t", value, present, test.value, test.present)
			}
		})
	}
}

// TestAwaitedResultFactRoundTrip preserves explicit true, false, and absent await evidence.
func TestAwaitedResultFactRoundTrip(t *testing.T) {
	for _, test := range []struct {
		name    string
		value   any
		present bool
	}{
		{"awaited", true, true}, {"unawaited", false, true}, {"absent", nil, false}, {"invalid", "true", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			edge := &Edge{Kind: EdgeReturnsTo, Meta: map[string]any{}}
			if test.value != nil {
				edge.Meta[MetaCallResultAwaited] = test.value
			}
			fact := DataflowFactFromEdge(edge)
			roundtrip := CloneDataflowFact(fact).ToEdge("callee")
			value, present := roundtrip.Meta[MetaCallResultAwaited]
			if present != test.present || (present && value != test.value) {
				t.Fatalf("await evidence = %v/%t, want %v/%t", value, present, test.value, test.present)
			}
		})
	}
}

func TestFlowFactBuilderCompleteCallUsesExactColumn(t *testing.T) {
	facts := &FlowFactBuilder{}
	facts.BeginCollection()
	facts.AddCall(CallFact{Caller: "run", Callee: "sink", CallLine: 3, CallCol: 20, BaseComplete: true})
	facts.AddCall(CallFact{Caller: "run", Callee: "sink", CallLine: 3, CallCol: 29, BaseComplete: false})
	if !facts.HasBaseCompleteCallAt("run", "sink", 3, 20) || facts.HasBaseCompleteCallAt("run", "sink", 3, 29) {
		t.Fatalf("same-line call completion is not column-scoped: %#v", facts.Calls)
	}
}

func TestDataflowFactFromEdgePreservesSemanticProjection(t *testing.T) {
	edge := &Edge{
		From: ToNode{NodeKind: KindLocal, Name: "From", IsResolved: false}.ToNodeID(),
		To:   ToNode{NodeKind: KindParam, Name: "target", IsResolved: true}.ToNodeID(), Kind: EdgeArgOf,
		SourceFile: "main.go", Line: 12, SourceCol: 9, ArgCount: ArityPtr(ExactArity(2)),
		Origin: OriginASTInferred, TargetModuleClass: ModuleLocalProject, ResolutionState: ResolutionResolved, TargetRelation: RelationSameProject, ResolutionEvidence: EvidenceLexicalScope, Vias: []string{"parser"},
		Meta: map[string]any{
			MetaArgIndex: int64(1), MetaSemanticSource: "go",
			MetaSemanticCategory: "query", MetaQueryKey: "id", MetaBindingVar: "value",
			MetaHelper: "bind", MetaCalleeTarget: "lookup", MetaSemanticType: "string",
			MetaMode: "sync", MetaDispatch: MetaDispatchStatic, MetaBinding: "direct",
			MetaReceiverType: "Runtime", MetaReceiverEvidence: ReceiverEvidenceExplicit,
			MetaReturnUsage: "query-result", MetaReturnsToCall: true,
			MetaRefContext: "assignment",
		},
	}
	fact := DataflowFactFromEdge(edge)
	if fact.SourceKey != edge.From || fact.TargetID != edge.To || fact.Kind != edge.Kind {
		t.Fatalf("endpoint projection mismatch: %#v", fact)
	}
	if fact.SourceFile != edge.SourceFile || fact.Line != edge.Line || fact.SourceCol != edge.SourceCol {
		t.Fatalf("occurrence projection mismatch: %#v", fact)
	}
	if fact.ArgIndex != 1 || !fact.HasArgIndex || fact.SemanticSource != "go" || fact.SemanticCategory != "query" || fact.QueryKey != "id" || fact.BindingVar != "value" || fact.Helper != "bind" || fact.CalleeTarget != "lookup" || fact.SemanticType != "string" || fact.Mode != "sync" || fact.Dispatch != MetaDispatchStatic || fact.Binding != "direct" || fact.ReceiverType != "Runtime" || fact.ReceiverEvidence != ReceiverEvidenceExplicit {
		t.Fatalf("semantic projection mismatch: %#v", fact)
	}
	if fact.TargetModuleClass != edge.TargetModuleClass || fact.ResolutionState != edge.ResolutionState || fact.TargetRelation != edge.TargetRelation || fact.ResolutionEvidence != edge.ResolutionEvidence || len(fact.Vias) != 1 || fact.Vias[0] != "parser" {
		t.Fatalf("edge evidence was not retained: %#v", fact)
	}
	if fact.ArgCount == nil || *fact.ArgCount != *edge.ArgCount {
		t.Fatalf("argument count was not retained: %#v", fact.ArgCount)
	}
	if fact.ReturnUsage != "query-result" || !fact.ReturnsToCall || fact.RefContext != "assignment" {
		t.Fatalf("derived metadata was not retained: %#v", fact)
	}
}

func TestCallSiteIdentityPairsArgumentsAndResults(t *testing.T) {
	baseMeta := map[string]any{MetaCalleeTarget: "pkg.Transform", MetaScopeID: "scope"}
	argument := &Edge{From: "value", To: "callee", Kind: EdgeArgOf, SourceFile: "pkg/main.go", Line: 12, SourceCol: 8, Meta: cloneMeta(baseMeta)}
	result := &Edge{From: "callee", To: "result", Kind: EdgeReturnsTo, SourceFile: "pkg/main.go", Line: 12, SourceCol: 8, Meta: cloneMeta(baseMeta)}
	EnsureCallSiteIdentity(argument)
	EnsureCallSiteIdentity(result)
	if argument.Meta[MetaCallSiteID] == "" || argument.Meta[MetaCallSiteID] != result.Meta[MetaCallSiteID] {
		t.Fatalf("callsite identities differ: argument=%q result=%q", argument.Meta[MetaCallSiteID], result.Meta[MetaCallSiteID])
	}
	if argument.Meta[MetaOccurrenceID] != result.Meta[MetaOccurrenceID] {
		t.Fatalf("occurrence identities differ: argument=%q result=%q", argument.Meta[MetaOccurrenceID], result.Meta[MetaOccurrenceID])
	}
	result.SourceCol++
	delete(result.Meta, MetaCallSiteID)
	delete(result.Meta, MetaOccurrenceID)
	EnsureCallSiteIdentity(result)
	if argument.Meta[MetaCallSiteID] == result.Meta[MetaCallSiteID] {
		t.Fatal("distinct source occurrences shared one callsite identity")
	}
}

func TestCallSiteIdentityIgnoresTargetProjection(t *testing.T) {
	call := &Edge{Kind: EdgeCalls, To: "unresolved:function:Command", SourceFile: "main.go", Line: 8, SourceCol: 12}
	result := &Edge{
		Kind: EdgeReturnsTo, From: "stdlib::os/exec.Command", SourceFile: "main.go", Line: 8, SourceCol: 12,
		Meta: map[string]any{MetaCalleeTarget: "stdlib::os/exec.Command"},
	}
	EnsureCallSiteIdentity(call)
	EnsureCallSiteIdentity(result)
	if call.Meta[MetaCallSiteID] != result.Meta[MetaCallSiteID] {
		t.Fatalf("same invocation must survive target resolution: call=%q result=%q", call.Meta[MetaCallSiteID], result.Meta[MetaCallSiteID])
	}
}

func cloneMeta(value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = item
	}
	return result
}

func TestDataflowFactToEdgeMaterializesResolverEdge(t *testing.T) {
	fact := DataflowFact{
		Kind: EdgeArgOf, TargetID: "target", SourceFile: "main.go", Line: 12, SourceCol: 9,
		ArgIndex: 1, HasArgIndex: true, ReturnIndex: 0, HasReturnIndex: true,
		ArgCount: ArityPtr(ExactArity(2)), Origin: OriginASTInferred,
		TargetModuleClass: ModuleLocalProject, ResolutionState: ResolutionResolved,
		TargetRelation: RelationSameProject, ResolutionEvidence: EvidenceLexicalScope,
		CallBoundaryKind: CallBoundaryRPC, Vias: []string{"parser"},
		SemanticSource: "go", ReceiverType: "Runtime", ReceiverEvidence: ReceiverEvidenceExplicit,
	}
	edge := fact.ToEdge("resolved-source")
	if edge.From != "resolved-source" || edge.To != "target" || edge.SourceFile != "main.go" || edge.Line != 12 || edge.SourceCol != 9 {
		t.Fatalf("resolver edge occurrence mismatch: %#v", edge)
	}
	if edge.Meta[MetaArgIndex] != 1 || edge.Meta[MetaReturnPosition] != 0 || edge.Meta[MetaSemanticSource] != "go" || edge.Meta[MetaReceiverEvidence] != ReceiverEvidenceExplicit {
		t.Fatalf("resolver edge metadata mismatch: %#v", edge.Meta)
	}
	if edge.ArgCount == fact.ArgCount || *edge.ArgCount != *fact.ArgCount || len(edge.Vias) != 1 || edge.Vias[0] != "parser" {
		t.Fatalf("resolver edge mutable fields were not copied: %#v", edge)
	}
}

func TestPendingFactDedupPreservesDistinctEvidence(t *testing.T) {
	result := &ExtractionResult{}
	result.AddPendingDataflowFact(&Edge{
		From: ToNode{NodeKind: KindLocal, Name: "From", IsResolved: false}.ToNodeID(),
		To:   ToNode{NodeKind: KindLocal, Name: "target", IsResolved: true}.ToNodeID(), Kind: EdgeValueFlow,
		Origin: OriginASTInferred, TargetModuleClass: ModuleLocalProject, ResolutionState: ResolutionResolved, Vias: []string{"parser"},
		ArgCount: ArityPtr(ExactArity(1)),
	})
	result.AddPendingDataflowFact(&Edge{
		From: ToNode{NodeKind: KindLocal, Name: "From", IsResolved: false}.ToNodeID(),
		To:   ToNode{NodeKind: KindLocal, Name: "target", IsResolved: true}.ToNodeID(), Kind: EdgeValueFlow,
		Origin: OriginSpeculative, TargetModuleClass: ModuleDependency, ResolutionState: ResolutionExternal, Vias: []string{"semantic"},
		ArgCount: ArityPtr(ExactArity(2)),
	})
	if len(result.PendingDataflowFacts) != 2 {
		t.Fatalf("distinct evidence was deduplicated: %#v", result.PendingDataflowFacts)
	}
}
