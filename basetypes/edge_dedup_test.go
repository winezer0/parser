package basetypes

import "testing"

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
