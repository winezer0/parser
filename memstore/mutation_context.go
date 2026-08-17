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

func (m *MemoryStore) RemoveEdgeContext(ctx context.Context, from, to string, kind basetypes.EdgeKind) (bool, error) {
	if err := mutationContext(ctx); err != nil {
		return false, err
	}
	removed := m.RemoveEdge(from, to, kind)
	return removed, mutationContext(ctx)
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

func (m *MemoryStore) ReindexEdgeContext(ctx context.Context, e *basetypes.Edge, oldTo string) error {
	if err := mutationContext(ctx); err != nil {
		return err
	}
	m.ReindexEdge(e, oldTo)
	return mutationContext(ctx)
}
