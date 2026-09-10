package memstore

import (
	"context"

	"github.com/winezer0/parser/basetypes"
)

func mutationContext(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

func (m *MemoryStore) AddNodeContext(ctx context.Context, n *basetypes.Node) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	m.AddNode(n)
	return mutationContext(ctx)
}

func (m *MemoryStore) AddBatchContext(ctx context.Context, nodes []*basetypes.Node, edges []*basetypes.Edge) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	m.AddBatch(nodes, edges)
	return mutationContext(ctx)
}

func (m *MemoryStore) AddEdgeContext(ctx context.Context, e *basetypes.Edge) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	m.AddEdge(e)
	return mutationContext(ctx)
}

// RemoveEdgeContext removes every matching endpoint-and-kind relation while honoring cancellation.
func (m *MemoryStore) RemoveEdgeContext(ctx context.Context, from, to string, kind basetypes.EdgeKind) (bool, error) {
	if err := mutationContext(ctx); err != nil {
		return false, err
	}
	removed := m.RemoveEdge(from, to, kind)
	return removed, mutationContext(ctx)
}

// RemoveEdgesByKeyContext removes exact edge identities while honoring cancellation.
func (m *MemoryStore) RemoveEdgesByKeyContext(ctx context.Context, keys []basetypes.EdgeKey) (int, error) {
	if err := mutationContext(ctx); err != nil {
		return 0, err
	}
	removed := m.RemoveEdgesByKey(keys)
	return removed, mutationContext(ctx)
}

// ApplyEdgeMutationContext atomically applies exact removals and edge upserts.
func (m *MemoryStore) ApplyEdgeMutationContext(ctx context.Context, mutation basetypes.EdgeMutation) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	if err := m.applyEdgeMutation(mutation); err != nil {
		return err
	}
	return mutationContext(ctx)
}

func (m *MemoryStore) SetEdgeProvenanceContext(ctx context.Context, e *basetypes.Edge, origin string) (bool, error) {
	if err := mutationContext(ctx); err != nil {
		return false, err
	}
	changed := m.SetEdgeProvenance(e, origin)
	return changed, mutationContext(ctx)
}

func (m *MemoryStore) PersistEdgeAttributesContext(ctx context.Context, e *basetypes.Edge) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	m.PersistEdgeAttributes(e)
	return mutationContext(ctx)
}

func (m *MemoryStore) ReindexEdgeByKeyContext(ctx context.Context, oldKey basetypes.EdgeKey, e *basetypes.Edge) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	m.ReindexEdgeByKey(oldKey, e)
	return mutationContext(ctx)
}
