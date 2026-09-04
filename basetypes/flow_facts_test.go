package basetypes

import "testing"

func TestDataflowFactRoundTripPreservesSemanticProjection(t *testing.T) {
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
	sourceID := ToNode{NodeKind: KindLocal, Name: "source", IsResolved: true}.ToNodeID()
	got := fact.ToEdge(sourceID)
	if got.From != sourceID || got.To != edge.To || got.Kind != edge.Kind {
		t.Fatalf("endpoint projection mismatch: %#v", got)
	}
	if got.SourceFile != edge.SourceFile || got.Line != edge.Line || got.SourceCol != edge.SourceCol {
		t.Fatalf("occurrence projection mismatch: %#v", got)
	}
	for key, want := range map[string]any{
		MetaArgIndex: 1, MetaSemanticSource: "go",
		MetaSemanticCategory: "query", MetaQueryKey: "id", MetaBindingVar: "value",
		MetaHelper: "bind", MetaCalleeTarget: "lookup", MetaSemanticType: "string",
		MetaMode: "sync", MetaDispatch: MetaDispatchStatic, MetaBinding: "direct",
		MetaReceiverType: "Runtime", MetaReceiverEvidence: ReceiverEvidenceExplicit,
	} {
		if got.Meta[key] != want {
			t.Fatalf("metadata %s = %#v, want %#v", key, got.Meta[key], want)
		}
	}
	if got.TargetModuleClass != edge.TargetModuleClass || got.ResolutionState != edge.ResolutionState || got.TargetRelation != edge.TargetRelation || got.ResolutionEvidence != edge.ResolutionEvidence || len(got.Vias) != 1 || got.Vias[0] != "parser" {
		t.Fatalf("edge evidence was not retained: %#v", got)
	}
	if got.ArgCount == nil || *got.ArgCount != *edge.ArgCount {
		t.Fatalf("argument count was not retained: %#v", got.ArgCount)
	}
	for key, want := range map[string]any{MetaReturnUsage: "query-result", MetaReturnsToCall: true, MetaRefContext: "assignment"} {
		if got.Meta[key] != want {
			t.Fatalf("derived metadata %s = %#v, want %#v", key, got.Meta[key], want)
		}
	}
	if got.Meta[MetaArgIndex] != 1 {
		t.Fatalf("zero-based argument metadata was not retained: %#v", got.Meta)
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
