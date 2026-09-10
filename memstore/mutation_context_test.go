package memstore

import (
	"context"
	"errors"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

var _ MutationWriter = (*MemoryStore)(nil)

type cancelOnThirdCheckContext struct {
	context.Context
	checks int
	done   chan struct{}
}

func (c *cancelOnThirdCheckContext) Err() error {
	c.checks++
	if c.checks >= 3 {
		if c.checks == 3 {
			close(c.done)
		}
		return context.Canceled
	}
	return nil
}

func (c *cancelOnThirdCheckContext) Done() <-chan struct{} {
	return c.done
}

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

// TestApplyEdgeMutationContextIsAtomic verifies validation precedes every write.
func TestApplyEdgeMutationContextIsAtomic(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	old := &basetypes.Edge{From: "a", To: "b", Kind: basetypes.EdgeCalls, SourceFile: "a.go", Line: 1}
	store.AddEdge(old)
	missing := basetypes.EdgeKey{From: "missing", To: "b", Kind: basetypes.EdgeCalls}
	_, err := store.ApplyEdgeMutationContext(context.Background(), basetypes.EdgeMutation{
		RemoveKeys:  []basetypes.EdgeKey{basetypes.EdgeKeyOf(old), missing},
		UpsertEdges: []*basetypes.Edge{{From: "c", To: "d", Kind: basetypes.EdgeReferences}},
	})
	if err == nil {
		t.Fatal("ApplyEdgeMutationContext accepted a missing removal key")
	}
	remaining := store.getOutEdges("a")
	if len(remaining) != 1 || basetypes.EdgeKeyOf(remaining[0]) != basetypes.EdgeKeyOf(old) {
		t.Fatalf("failed mutation changed edges: %#v", remaining)
	}
}

func TestApplyEdgeMutationContextChecksCancellationAfterLock(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	ctx := &cancelOnThirdCheckContext{Context: context.Background(), done: make(chan struct{})}
	result, err := store.ApplyEdgeMutationContext(ctx, basetypes.EdgeMutation{
		UpsertEdges: []*basetypes.Edge{{From: "a", To: "b", Kind: basetypes.EdgeCalls}},
	})
	if !errors.Is(err, context.Canceled) || result != (basetypes.EdgeMutationResult{}) {
		t.Fatalf("result, error = %#v, %v, want zero result and context.Canceled", result, err)
	}
	if edges := store.getOutEdges("a"); len(edges) != 0 {
		t.Fatalf("cancelled mutation wrote edges: %#v", edges)
	}
}

func TestApplyEdgeMutationContextClonesUpserts(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	edge := &basetypes.Edge{
		From: "a", To: "b", Kind: basetypes.EdgeCalls,
		Origin: "original", Meta: map[string]any{
			"source": "original", "nested": map[string]any{"value": "original"},
		}, Vias: []string{"ast"},
	}
	if _, err := store.ApplyEdgeMutationContext(context.Background(), basetypes.EdgeMutation{UpsertEdges: []*basetypes.Edge{edge}}); err != nil {
		t.Fatalf("ApplyEdgeMutationContext: %v", err)
	}
	edge.Origin = "mutated"
	edge.Meta["source"] = "mutated"
	edge.Meta["nested"].(map[string]any)["value"] = "mutated"
	edge.Vias[0] = "mutated"
	stored := store.getOutEdges("a")[0]
	if stored.Origin != "original" || stored.Meta["source"] != "original" ||
		stored.Meta["nested"].(map[string]any)["value"] != "original" || stored.Vias[0] != "ast" {
		t.Fatalf("stored edge aliases mutation input: %#v", stored)
	}
}

func TestApplyEdgeMutationContextUsesExplicitReplacements(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	first := &basetypes.Edge{From: "a", To: "b", Kind: basetypes.EdgeCalls, SourceFile: "a.go", Line: 1}
	removed := &basetypes.Edge{From: "x", To: "y", Kind: basetypes.EdgeReferences, SourceFile: "x.go", Line: 2}
	store.AddEdge(first)
	store.AddEdge(removed)
	replacement := &basetypes.Edge{From: "c", To: "d", Kind: basetypes.EdgeImplements, SourceFile: "a.go", Line: 1}
	added := &basetypes.Edge{From: "m", To: "n", Kind: basetypes.EdgeCalls}
	result, err := store.ApplyEdgeMutationContext(context.Background(), basetypes.EdgeMutation{
		Replacements: []basetypes.EdgeReplacement{{OldKey: basetypes.EdgeKeyOf(first), New: replacement}},
		RemoveKeys:   []basetypes.EdgeKey{basetypes.EdgeKeyOf(removed)},
		UpsertEdges:  []*basetypes.Edge{added},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result != (basetypes.EdgeMutationResult{Removed: 1, Added: 1, Updated: 1}) {
		t.Fatalf("result = %#v", result)
	}
	if first.From != "c" || first.To != "d" || first.Kind != basetypes.EdgeImplements {
		t.Fatalf("stored replacement did not preserve original pointer: %#v", first)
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
