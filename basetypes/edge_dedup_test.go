package basetypes

import (
	"reflect"
	"testing"
)

func TestDeduplicateEdges_MergesOriginOnlyDifference(t *testing.T) {
	result := &ExtractionResult{}
	low := &Edge{
		From: "NODE::[file]::[a.go]::[a.go]::[1]::[0]",
		To:   "UNRS::[function]::[Run]::[]::[-1]::[-1]",
		Kind: EdgeCalls, SourceFile: "a.go", Line: 10,
		Origin: OriginTextMatched,
	}
	high := &Edge{
		From: "NODE::[file]::[a.go]::[a.go]::[1]::[0]",
		To:   "UNRS::[function]::[Run]::[]::[-1]::[-1]",
		Kind: EdgeCalls, SourceFile: "a.go", Line: 10,
		Origin:     OriginASTResolved,
		Confidence: 0.9, ConfidenceLabel: "high",
	}
	result.Edges = []*Edge{low, high}

	result.DeduplicateEdges()

	if len(result.Edges) != 1 {
		t.Fatalf("edge count = %d, want 1", len(result.Edges))
	}
	got := result.Edges[0]
	if got.Origin != OriginASTResolved {
		t.Fatalf("origin = %q, want %q", got.Origin, OriginASTResolved)
	}
	if got.ResolutionTier() != TierAST {
		t.Fatalf("tier = %q, want %q", got.ResolutionTier(), TierAST)
	}
	if got.Confidence != 0.9 || got.ConfidenceLabel != "high" {
		t.Fatalf("confidence not upgraded: score=%v label=%q", got.Confidence, got.ConfidenceLabel)
	}
}

// TestEdgeResolutionTier verifies that resolution tier is derived from origin.
func TestEdgeResolutionTier(t *testing.T) {
	tests := []struct {
		name   string
		edge   *Edge
		expect string
	}{
		{name: "lsp", edge: &Edge{Origin: OriginLSPResolved}, expect: TierLSP},
		{name: "ast", edge: &Edge{Origin: OriginASTResolved}, expect: TierAST},
		{name: "heuristic", edge: &Edge{Origin: OriginTextMatched}, expect: TierHeuristic},
		{name: "nil", edge: nil, expect: TierHeuristic},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.edge.ResolutionTier(); got != test.expect {
				t.Fatalf("ResolutionTier() = %q, want %q", got, test.expect)
			}
		})
	}
}

func TestAddEdge_MergesDuplicateOrigin(t *testing.T) {
	result := &ExtractionResult{}
	base := &Edge{
		From: "NODE::[file]::[a.go]::[a.go]::[1]::[0]",
		To:   "UNRS::[import]::[./x]::[]::[-1]::[-1]",
		Kind: EdgeImports, Source: SourceLocal, SourceFile: "a.go", Line: 3,
		Origin: OriginASTInferred,
		Meta:   map[string]any{MetaSource: SourceLocal},
	}
	upgrade := &Edge{
		From: "NODE::[file]::[a.go]::[a.go]::[1]::[0]",
		To:   "UNRS::[import]::[./x]::[]::[-1]::[-1]",
		Kind: EdgeImports, Source: SourceLocal, SourceFile: "a.go", Line: 3,
		Origin: OriginASTResolved,
		Meta:   map[string]any{MetaSource: SourceLocal},
	}

	result.AddEdge(base)
	result.AddEdge(upgrade)

	if len(result.Edges) != 1 {
		t.Fatalf("edge count = %d, want 1", len(result.Edges))
	}
	if result.Edges[0].Origin != OriginASTResolved {
		t.Fatalf("origin = %q, want %q", result.Edges[0].Origin, OriginASTResolved)
	}
	if _, ok := result.Edges[0].Meta[MetaSource]; ok {
		t.Fatal("import edge must not mirror Source in MetaSource")
	}
}

func TestDeduplicateEdgesPreservesViaFromEitherDuplicate(t *testing.T) {
	base := &Edge{
		From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
		Origin: OriginASTResolved,
	}
	withVia := &Edge{
		From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
		Origin: OriginASTResolved, Vias: []string{ViaGRPCStub},
	}

	for _, edges := range [][]*Edge{{base, withVia}, {withVia, base}} {
		result := &ExtractionResult{Edges: edges}
		result.DeduplicateEdges()
		if len(result.Edges) != 1 || len(result.Edges[0].Vias) != 1 || result.Edges[0].Vias[0] != ViaGRPCStub {
			t.Fatalf("deduplicated Vias = %#v, want %q", result.Edges[0].Vias, ViaGRPCStub)
		}
	}
}

func TestStableEdgeSignatureIgnoresDerivedMeta(t *testing.T) {
	base := &Edge{
		From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
		Meta: map[string]any{
			MetaBinding:        "service",
			MetaReturnUsage:    "assigned",
			MetaRefContext:     "parameter_type",
			MetaSemanticSource: "ast",
			MetaConfidence:     0.4,
			MetaOrigin:         "ast_resolved",
		},
	}
	changedDerived := &Edge{
		From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
		Meta: map[string]any{
			MetaBinding:        "service",
			MetaReturnUsage:    "discarded",
			MetaRefContext:     "call",
			MetaSemanticSource: "lsp",
			MetaConfidence:     0.9,
			MetaOrigin:         "lsp_resolved",
		},
	}

	if StableEdgeSignature(base) != StableEdgeSignature(changedDerived) {
		t.Fatal("derived metadata must not change the stable edge signature")
	}

	semanticChange := *changedDerived
	semanticChange.Meta = map[string]any{MetaBinding: "repository"}
	if StableEdgeSignature(base) == StableEdgeSignature(&semanticChange) {
		t.Fatal("semantic metadata must remain part of the stable edge signature")
	}
}

func TestDeduplicateEdgesMergesDerivedMetaFromEitherDuplicate(t *testing.T) {
	withUsage := &Edge{
		From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
		Meta: map[string]any{MetaReturnUsage: "assigned", MetaRefContext: "parameter_type"},
	}
	withoutUsage := &Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3}

	for _, edges := range [][]*Edge{{withoutUsage, withUsage}, {withUsage, withoutUsage}} {
		result := &ExtractionResult{Edges: edges}
		result.DeduplicateEdges()
		if len(result.Edges) != 1 {
			t.Fatalf("edge count = %d, want 1", len(result.Edges))
		}
		meta := result.Edges[0].Meta
		if meta[MetaReturnUsage] != "assigned" || meta[MetaRefContext] != "parameter_type" {
			t.Fatalf("derived metadata was lost: %#v", meta)
		}
	}
}

func TestDeduplicateEdgesMergesConflictingDerivedMetaDeterministically(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		assigned := &Edge{
			From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
			Meta: map[string]any{MetaReturnUsage: ReturnUsageAssigned, MetaRefContext: RefContextCall},
		}
		discarded := &Edge{
			From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3,
			Meta: map[string]any{MetaReturnUsage: ReturnUsageDiscarded, MetaRefContext: RefContextParameterType},
		}
		edges := []*Edge{assigned, discarded}
		if reverse {
			edges = []*Edge{discarded, assigned}
		}
		result := &ExtractionResult{Edges: edges}
		result.DeduplicateEdges()
		meta := result.Edges[0].Meta
		if meta[MetaReturnUsage] != ReturnUsageAssigned || meta[MetaRefContext] != RefContextCall {
			t.Fatalf("derived metadata merge = %#v", meta)
		}
	}
}

func TestDeduplicateEdgesMergesAllViasDeterministically(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		first := &Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3, Vias: []string{ViaTemporalStub}}
		second := &Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "main.go", Line: 3, Vias: []string{ViaGRPCStub}}
		edges := []*Edge{first, second}
		if reverse {
			edges = []*Edge{second, first}
		}
		result := &ExtractionResult{Edges: edges}
		result.DeduplicateEdges()
		want := []string{ViaGRPCStub, ViaTemporalStub}
		if len(result.Edges) != 1 || !reflect.DeepEqual(result.Edges[0].Vias, want) {
			t.Fatalf("merged Vias = %#v, want %#v", result.Edges[0].Vias, want)
		}
		if len(result.Edges[0].Meta) != 0 {
			t.Fatalf("Via conflict must not create metadata: %#v", result.Edges[0].Meta)
		}
	}
}
