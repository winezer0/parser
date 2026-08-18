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

func TestMustReadPropagatesCancellation(t *testing.T) {
	store := NewMemoryStore(nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	defer func() {
		err, _ := recover().(error)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("panic = %v, want context.Canceled", err)
		}
	}()
	MustReadAllNodes(ctx, store)
}
