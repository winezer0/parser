package basetypes

import "testing"

func TestExtractionResultIndexesHandleEmptyAndNilResults(t *testing.T) {
	var nilResult *ExtractionResult
	nilResult.rebuildIndexes()
	if got := nilResult.AddNode(&Node{ID: "local", Kind: KindLocal}); got != "" {
		t.Fatalf("nil result AddNode = %q, want empty ID", got)
	}
	nilResult.AddEdge(&Edge{From: "a", To: "b", Kind: EdgeCalls})

	result := &ExtractionResult{}
	result.rebuildIndexes()
	result.AddNode(&Node{ID: "function", Kind: KindFunction})
	result.AddEdge(&Edge{From: "a", To: "b", Kind: EdgeCalls})
	if len(result.Nodes) != 1 || len(result.Edges) != 1 {
		t.Fatalf("empty result additions = %d nodes, %d edges, want 1, 1", len(result.Nodes), len(result.Edges))
	}
}

func TestExtractionResultPrivateIndexRefreshAfterDirectSliceChanges(t *testing.T) {
	result := &ExtractionResult{}
	result.AddNode(&Node{ID: "local-old", Kind: KindLocal})
	result.AddEdge(&Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "a.go", Line: 1})

	result.Nodes = []*Node{{ID: "local-new", Kind: KindLocal}}
	result.Edges = []*Edge{{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "a.go", Line: 2, Origin: OriginTextMatched}}
	result.rebuildIndexes()

	if got := result.AddNode(&Node{ID: "local-new", Kind: KindLocal}); got != "local-new" || len(result.Nodes) != 1 {
		t.Fatalf("rebuilt node index returned %q with %d nodes", got, len(result.Nodes))
	}
	result.AddEdge(&Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "a.go", Line: 2, Origin: OriginASTResolved})
	if len(result.Edges) != 1 || result.Edges[0].Origin != OriginASTResolved {
		t.Fatalf("rebuilt edge index did not merge duplicate: %#v", result.Edges)
	}
}

func TestAddEdgeKeepsSemanticMetadataConflictsDistinct(t *testing.T) {
	result := &ExtractionResult{}
	result.AddEdge(&Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "a.go", Line: 1, Meta: map[string]any{MetaBinding: "service"}})
	result.AddEdge(&Edge{From: "caller", To: "target", Kind: EdgeCalls, SourceFile: "a.go", Line: 1, Meta: map[string]any{MetaBinding: "repository"}})
	if len(result.Edges) != 2 {
		t.Fatalf("semantic metadata conflict edge count = %d, want 2", len(result.Edges))
	}
}
