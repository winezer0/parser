package memstore

import (
	"maps"

	"github.com/winezer0/parser/basetypes"
)

// Snapshot returns a copy of all current nodes and edges, useful for testing and external serialization.
func (m *MemoryStore) Snapshot() ([]*basetypes.Node, []*basetypes.Edge) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	nodes := make([]*basetypes.Node, 0, len(m.nodes))
	for _, n := range m.nodes {
		if n != nil {
			nodes = append(nodes, n)
		}
	}
	edges := make([]*basetypes.Edge, 0)
	seen := make(map[*basetypes.Edge]struct{}, len(m.outEdges))
	for _, es := range m.outEdges {
		for _, e := range es {
			if e == nil {
				continue
			}
			if _, ok := seen[e]; ok {
				continue
			}
			seen[e] = struct{}{}
			edges = append(edges, e)
		}
	}
	return nodes, edges
}

// Clone creates a deep copy of the MemoryStore.
func (m *MemoryStore) Clone() *MemoryStore {
	nodes, edges := m.Snapshot()
	nodeCopies := make([]*basetypes.Node, len(nodes))
	for i, n := range nodes {
		nodeCopies[i] = cloneNode(n)
	}
	edgeCopies := make([]*basetypes.Edge, len(edges))
	for i, e := range edges {
		edgeCopies[i] = cloneEdge(e)
	}
	return NewMemoryStore(nodeCopies, edgeCopies)
}

// cloneNode creates a deep copy of a node.
func cloneNode(n *basetypes.Node) *basetypes.Node {
	if n == nil {
		return nil
	}
	c := *n
	if n.Meta != nil {
		c.Meta = maps.Clone(n.Meta)
	}
	return &c
}

// cloneEdge creates a deep copy of an edge.
func cloneEdge(e *basetypes.Edge) *basetypes.Edge {
	if e == nil {
		return nil
	}
	c := *e
	if e.Meta != nil {
		c.Meta = maps.Clone(e.Meta)
	}
	return &c
}
