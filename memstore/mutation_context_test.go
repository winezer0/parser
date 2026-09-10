package memstore

import (
	"context"
	"errors"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

var _ MutationWriter = (*MemoryStore)(nil)

func TestMutationWriterHonorsCancellation(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.AddNodeContext(ctx, testNodeA()); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddNodeContext error = %v, want context.Canceled", err)
	}
	if got := store.nodeCount(); got != 0 {
		t.Fatalf("cancelled mutation inserted %d nodes", got)
	}
}

// TestRemoveEdgesByKeyContextRemovesOnlyExactSlot verifies exact removal preserves sibling relation slots.
func TestRemoveEdgesByKeyContextRemovesOnlyExactSlot(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	edges := []*basetypes.Edge{
		{From: "source", To: "target", Kind: basetypes.EdgeTypeCandidate, Meta: map[string]any{basetypes.MetaTypeCandidateRole: string(basetypes.TypeCandidateValue)}},
		{From: "source", To: "target", Kind: basetypes.EdgeTypeCandidate, Meta: map[string]any{basetypes.MetaTypeCandidateRole: string(basetypes.TypeCandidateReturn), basetypes.MetaReturnPosition: 1}},
	}
	for _, edge := range edges {
		store.AddEdge(edge)
	}
	removed, err := store.RemoveEdgesByKeyContext(context.Background(), []basetypes.EdgeKey{basetypes.EdgeKeyOf(edges[0])})
	if err != nil || removed != 1 {
		t.Fatalf("RemoveEdgesByKeyContext() = %d, %v, want 1, nil", removed, err)
	}
	remaining := store.getOutEdges("source")
	if len(remaining) != 1 || basetypes.EdgeRelationIdentity(remaining[0]) != "candidate:return:1" {
		t.Fatalf("remaining edges = %#v", remaining)
	}
}

func TestContextReaderPropagatesCancellation(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := store.AllNodesContext(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
