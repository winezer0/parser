package memstore

import (
	"context"
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/edgemutation"
)

// applyEdgeMutation validates every removal before changing either adjacency index.
func (m *MemoryStore) applyEdgeMutation(ctx context.Context, mutation basetypes.EdgeMutation) (basetypes.EdgeMutationResult, error) {
	prepared, err := edgemutation.Prepare(mutation)
	if err != nil {
		return basetypes.EdgeMutationResult{}, err
	}
	if err := mutationContext(ctx); err != nil {
		return basetypes.EdgeMutationResult{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := mutationContext(ctx); err != nil {
		return basetypes.EdgeMutationResult{}, err
	}
	stored := make([]*basetypes.Edge, len(prepared.Replacements))
	for index, replacement := range prepared.Replacements {
		key := replacement.OldKey
		if !edgeKeyExists(m.outEdges[key.From], key) {
			return basetypes.EdgeMutationResult{}, fmt.Errorf("edge mutation old key not found for %q", key.From)
		}
		stored[index] = edgeByKey(m.outEdges[key.From], key)
	}
	for _, key := range prepared.RemoveKeys {
		if !edgeKeyExists(m.outEdges[key.From], key) {
			return basetypes.EdgeMutationResult{}, fmt.Errorf("edge mutation old key not found for %q", key.From)
		}
	}
	upsertExisting := make([]bool, len(prepared.UpsertEdges))
	for index, edge := range prepared.UpsertEdges {
		upsertExisting[index] = edgeKeyExists(m.outEdges[edge.From], basetypes.EdgeKeyOf(edge))
	}
	for _, replacement := range prepared.Replacements {
		key := replacement.OldKey
		_, m.outEdges[key.From] = removeEdgeByKeyFromSlice(m.outEdges[key.From], key)
		_, m.inEdges[key.To] = removeEdgeByKeyFromSlice(m.inEdges[key.To], key)
	}
	for _, key := range prepared.RemoveKeys {
		_, m.outEdges[key.From] = removeEdgeByKeyFromSlice(m.outEdges[key.From], key)
		_, m.inEdges[key.To] = removeEdgeByKeyFromSlice(m.inEdges[key.To], key)
	}
	result := basetypes.EdgeMutationResult{Removed: len(prepared.RemoveKeys), Updated: len(prepared.Replacements)}
	for index, replacement := range prepared.Replacements {
		edge := replacement.New
		if stored[index] != nil {
			*stored[index] = *edge
			edge = stored[index]
		}
		m.addEdgeLocked(edge)
	}
	counted := make(map[basetypes.EdgeKey]struct{}, len(prepared.UpsertEdges))
	for index, edge := range prepared.UpsertEdges {
		key := basetypes.EdgeKeyOf(edge)
		if _, duplicate := counted[key]; !duplicate {
			counted[key] = struct{}{}
			if upsertExisting[index] {
				result.Updated++
			} else {
				result.Added++
			}
		}
		m.addEdgeLocked(edge)
	}
	return result, nil
}

// edgeByKey returns the stored edge object for one exact identity.
func edgeByKey(edges []*basetypes.Edge, key basetypes.EdgeKey) *basetypes.Edge {
	for _, edge := range edges {
		if edge != nil && basetypes.EdgeKeyOf(edge) == key {
			return edge
		}
	}
	return nil
}
