package memstore

import (
	"context"
	"errors"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestContextReaderDelegatesAllQueries(t *testing.T) {
	store := NewMemoryStore(
		[]*basetypes.Node{testNodeA(), testNodeB(), testNodeC()},
		[]*basetypes.Edge{testEdgeAB(), testEdgeBA()},
	)
	ctx := context.Background()

	if node, err := store.GetNodeContext(ctx, testNodeIDA); err != nil || node == nil {
		t.Fatalf("GetNodeContext = %v, %v", node, err)
	}
	if edges, err := store.GetOutEdgesContext(ctx, testNodeIDA); err != nil || len(edges) != 1 {
		t.Fatalf("GetOutEdgesContext = %d, %v", len(edges), err)
	}
	if edges, err := store.GetInEdgesContext(ctx, testNodeIDA); err != nil || len(edges) != 1 {
		t.Fatalf("GetInEdgesContext = %d, %v", len(edges), err)
	}
	if edges, err := store.GetOutEdgesByNodeIDsContext(ctx, []string{testNodeIDA, testNodeIDB}); err != nil || len(edges) != 2 {
		t.Fatalf("GetOutEdgesByNodeIDsContext = %d, %v", len(edges), err)
	}
	if edges, err := store.GetInEdgesByNodeIDsContext(ctx, []string{testNodeIDA, testNodeIDB}); err != nil || len(edges) != 2 {
		t.Fatalf("GetInEdgesByNodeIDsContext = %d, %v", len(edges), err)
	}
	if nodes, err := store.AllNodesContext(ctx); err != nil || len(nodes) != 3 {
		t.Fatalf("AllNodesContext = %d, %v", len(nodes), err)
	}
	if edges, err := store.AllEdgesContext(ctx); err != nil || len(edges) != 2 {
		t.Fatalf("AllEdgesContext = %d, %v", len(edges), err)
	}
	if nodes, err := store.GetFileNodesContext(ctx, testFileB); err != nil || len(nodes) != 2 {
		t.Fatalf("GetFileNodesContext = %d, %v", len(nodes), err)
	}
	if nodes, err := store.FindNodesByNameContext(ctx, "B"); err != nil || len(nodes) != 1 {
		t.Fatalf("FindNodesByNameContext = %d, %v", len(nodes), err)
	}
	if node, err := store.GetNodeByQualNameContext(ctx, "pkg.A"); err != nil || node == nil {
		t.Fatalf("GetNodeByQualNameContext = %v, %v", node, err)
	}
	if nodes, err := store.GetNodesByIDsContext(ctx, []string{testNodeIDA, testNodeIDC}); err != nil || len(nodes) != 2 {
		t.Fatalf("GetNodesByIDsContext = %d, %v", len(nodes), err)
	}
	if nodes, err := store.NodesByKindContext(ctx, basetypes.KindFunction); err != nil || len(nodes) != 2 {
		t.Fatalf("NodesByKindContext = %d, %v", len(nodes), err)
	}
	if edges, err := store.EdgesByKindContext(ctx, basetypes.EdgeCalls); err != nil || len(edges) != 1 {
		t.Fatalf("EdgesByKindContext = %d, %v", len(edges), err)
	}
	if count, err := store.NodeCountContext(ctx); err != nil || count != 3 {
		t.Fatalf("NodeCountContext = %d, %v", count, err)
	}
}

func TestContextReaderStopsOnCancellation(t *testing.T) {
	store := NewMemoryStore([]*basetypes.Node{testNodeA()}, []*basetypes.Edge{testEdgeAB()})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	queries := []func() error{
		func() error { _, err := store.GetNodeContext(ctx, testNodeIDA); return err },
		func() error { _, err := store.GetOutEdgesContext(ctx, testNodeIDA); return err },
		func() error { _, err := store.GetInEdgesContext(ctx, testNodeIDA); return err },
		func() error { _, err := store.GetOutEdgesByNodeIDsContext(ctx, []string{testNodeIDA}); return err },
		func() error { _, err := store.GetInEdgesByNodeIDsContext(ctx, []string{testNodeIDA}); return err },
		func() error { _, err := store.AllNodesContext(ctx); return err },
		func() error { _, err := store.AllEdgesContext(ctx); return err },
		func() error { _, err := store.GetFileNodesContext(ctx, testFileA); return err },
		func() error { _, err := store.FindNodesByNameContext(ctx, "A"); return err },
		func() error { _, err := store.GetNodeByQualNameContext(ctx, "pkg.A"); return err },
		func() error { _, err := store.GetNodesByIDsContext(ctx, []string{testNodeIDA}); return err },
		func() error { _, err := store.NodesByKindContext(ctx, basetypes.KindFunction); return err },
		func() error { _, err := store.EdgesByKindContext(ctx, basetypes.EdgeCalls); return err },
		func() error { _, err := store.NodeCountContext(ctx); return err },
	}
	for index, query := range queries {
		if err := query(); !errors.Is(err, context.Canceled) {
			t.Errorf("query %d error = %v, want context.Canceled", index, err)
		}
	}
}
