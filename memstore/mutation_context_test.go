package memstore

import (
	"context"
	"errors"
	"testing"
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

func TestContextReaderPropagatesCancellation(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := store.AllNodesContext(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
