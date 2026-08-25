package basetypes

import "testing"

func TestDataflowFactRoundTripPreservesSemanticProjection(t *testing.T) {
	edge := &Edge{
		From: "UNRS::From::literal", To: "NODE::target", Kind: EdgeArgOf,
		SourceFile: "main.go", Line: 12, ArgCount: ArityPtr(ExactArity(2)),
		Origin: OriginASTInferred, Source: SourceLocal, Vias: []string{"parser"},
		Meta: map[string]any{
			MetaArgIndex: int64(1), MetaArgPosition: 1, MetaSemanticSource: "go",
			MetaSemanticCategory: "query", MetaQueryKey: "id", MetaBindingVar: "value",
			MetaHelper: "bind", MetaCalleeTarget: "lookup", MetaSemanticType: "string",
			MetaMode: "sync", MetaDispatch: MetaDispatchStatic, MetaBinding: "direct",
			MetaReceiverType: "Runtime", MetaReceiverTypeSource: ReceiverEvidenceExplicitAnnotation,
			MetaReturnUsage: "query-result", MetaReturnsToCall: true,
			MetaRefContext: "assignment",
		},
	}
	fact := DataflowFactFromEdge(edge)
	got := fact.ToEdge("NODE::source")
	if got.From != "NODE::source" || got.To != edge.To || got.Kind != edge.Kind {
		t.Fatalf("endpoint projection mismatch: %#v", got)
	}
	for key, want := range map[string]any{
		MetaArgIndex: 1, MetaArgPosition: 1, MetaSemanticSource: "go",
		MetaSemanticCategory: "query", MetaQueryKey: "id", MetaBindingVar: "value",
		MetaHelper: "bind", MetaCalleeTarget: "lookup", MetaSemanticType: "string",
		MetaMode: "sync", MetaDispatch: MetaDispatchStatic, MetaBinding: "direct",
		MetaReceiverType: "Runtime", MetaReceiverTypeSource: ReceiverEvidenceExplicitAnnotation,
	} {
		if got.Meta[key] != want {
			t.Fatalf("metadata %s = %#v, want %#v", key, got.Meta[key], want)
		}
	}
	if got.Source != edge.Source || len(got.Vias) != 1 || got.Vias[0] != "parser" {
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
		From: "UNRS::From::x", To: "NODE::target", Kind: EdgeValueFlow,
		Origin: OriginASTInferred, Source: SourceLocal, Vias: []string{"parser"},
		ArgCount: ArityPtr(ExactArity(1)),
	})
	result.AddPendingDataflowFact(&Edge{
		From: "UNRS::From::x", To: "NODE::target", Kind: EdgeValueFlow,
		Origin: OriginSpeculative, Source: SourceDep, Vias: []string{"semantic"},
		ArgCount: ArityPtr(ExactArity(2)),
	})
	if len(result.PendingDataflowFacts) != 2 {
		t.Fatalf("distinct evidence was deduplicated: %#v", result.PendingDataflowFacts)
	}
}
