package basetypes

import "testing"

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

func TestDataflowFactToEdgeMaterializesResolverEdge(t *testing.T) {
	fact := DataflowFact{
		Kind: EdgeArgOf, TargetID: "target", SourceFile: "main.go", Line: 12, SourceCol: 9,
		ArgIndex: 0, HasArgIndex: true, ReturnIndex: 0, HasReturnIndex: true,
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
	if edge.Meta[MetaArgIndex] != 0 || edge.Meta[MetaReturnPosition] != 0 || edge.Meta[MetaSemanticSource] != "go" || edge.Meta[MetaReceiverEvidence] != ReceiverEvidenceExplicit {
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
