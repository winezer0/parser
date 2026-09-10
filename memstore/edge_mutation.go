package memstore

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
)

// applyEdgeMutation validates every removal before changing either adjacency index.
func (m *MemoryStore) applyEdgeMutation(mutation basetypes.EdgeMutation) error {
	upserts := cloneMutationEdges(mutation.UpsertEdges)
	m.mu.Lock()
	defer m.mu.Unlock()
	seen := make(map[basetypes.EdgeKey]struct{}, len(mutation.RemoveKeys))
	removedEdges := make([]*basetypes.Edge, 0, len(mutation.RemoveKeys))
	for _, key := range mutation.RemoveKeys {
		if _, duplicate := seen[key]; duplicate {
			return fmt.Errorf("edge mutation contains duplicate removal key for %q", key.From)
		}
		seen[key] = struct{}{}
		if !edgeKeyExists(m.outEdges[key.From], key) {
			return fmt.Errorf("edge mutation removal key not found for %q", key.From)
		}
		removedEdges = append(removedEdges, edgeByKey(m.outEdges[key.From], key))
	}
	for _, edge := range upserts {
		if edge == nil {
			return fmt.Errorf("edge mutation contains nil upsert")
		}
	}
	for _, key := range mutation.RemoveKeys {
		_, m.outEdges[key.From] = removeEdgeByKeyFromSlice(m.outEdges[key.From], key)
		_, m.inEdges[key.To] = removeEdgeByKeyFromSlice(m.inEdges[key.To], key)
	}
	if len(removedEdges) == len(upserts) {
		for index, stored := range removedEdges {
			if stored != nil {
				*stored = *upserts[index]
				upserts[index] = stored
			}
		}
	}
	for _, edge := range upserts {
		m.addEdgeLocked(edge)
	}
	return nil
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

// cloneMutationEdges isolates stored rows from caller-owned edge objects.
func cloneMutationEdges(edges []*basetypes.Edge) []*basetypes.Edge {
	cloned := make([]*basetypes.Edge, len(edges))
	for index, edge := range edges {
		cloned[index] = basetypes.CloneEdge(edge)
	}
	return cloned
}
