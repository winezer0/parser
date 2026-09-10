package memstore

import "github.com/winezer0/parser/basetypes"

// removeNodeFromSlice removes the node with the given ID from the slice.
func removeNodeFromSlice(nodes []*basetypes.Node, id string) []*basetypes.Node {
	out := nodes[:0]
	for _, n := range nodes {
		if n != nil && n.ID != id {
			out = append(out, n)
		}
	}
	return out
}

// upsertEdgeByTarget overwrites an edge with the same complete identity or appends it.
func upsertEdgeByTarget(edges []*basetypes.Edge, e *basetypes.Edge) []*basetypes.Edge {
	for i, cur := range edges {
		if cur != nil && basetypes.EdgeKeyOf(cur) == basetypes.EdgeKeyOf(e) {
			edges[i] = e
			return edges
		}
	}
	return append(edges, e)
}

// upsertEdgeBySource overwrites an edge with the same complete identity or appends it.
func upsertEdgeBySource(edges []*basetypes.Edge, e *basetypes.Edge) []*basetypes.Edge {
	for i, cur := range edges {
		if cur != nil && basetypes.EdgeKeyOf(cur) == basetypes.EdgeKeyOf(e) {
			edges[i] = e
			return edges
		}
	}
	return append(edges, e)
}

// removeEdgeByKeyFromSlice removes exactly one complete edge identity.
func removeEdgeByKeyFromSlice(edges []*basetypes.Edge, key basetypes.EdgeKey) (bool, []*basetypes.Edge) {
	for index, edge := range edges {
		if edge != nil && basetypes.EdgeKeyOf(edge) == key {
			return true, append(edges[:index], edges[index+1:]...)
		}
	}
	return false, edges
}

// edgeKeyExists reports whether one complete edge identity is present.
func edgeKeyExists(edges []*basetypes.Edge, key basetypes.EdgeKey) bool {
	for _, edge := range edges {
		if edge != nil && basetypes.EdgeKeyOf(edge) == key {
			return true
		}
	}
	return false
}

// removeReindexedEdgeFromSlice removes an old identity even when its shared pointer was already mutated.
func removeReindexedEdgeFromSlice(edges []*basetypes.Edge, key basetypes.EdgeKey, replacement *basetypes.Edge) (bool, []*basetypes.Edge) {
	for index, edge := range edges {
		if edge != nil && (edge == replacement || basetypes.EdgeKeyOf(edge) == key) {
			return true, append(edges[:index], edges[index+1:]...)
		}
	}
	return false, edges
}

// removeEdgeFromSlice deletes a matching edge from the slice.
// fromOrTo: true matches on To, false matches on From.
func removeEdgeFromSlice(edges []*basetypes.Edge, id string, kind basetypes.EdgeKind, fromOrTo bool) (bool, []*basetypes.Edge) {
	for i, e := range edges {
		if e == nil || e.Kind != kind {
			continue
		}
		match := e.To == id
		if !fromOrTo {
			match = e.From == id
		}
		if match {
			return true, append(edges[:i], edges[i+1:]...)
		}
	}
	return false, edges
}

// removeEdgeFromSliceBySourceKind removes edges with the given source and kind from the incoming edge slice.
func removeEdgeFromSliceBySourceKind(edges []*basetypes.Edge, from string, kind basetypes.EdgeKind) []*basetypes.Edge {
	out := edges[:0]
	for _, e := range edges {
		if e != nil && !(e.From == from && e.Kind == kind) {
			out = append(out, e)
		}
	}
	return out
}

// copyEdges returns a shallow copy of the edge slice to prevent external code from mutating internal state.
func copyEdges(edges []*basetypes.Edge) []*basetypes.Edge {
	if len(edges) == 0 {
		return nil
	}
	out := make([]*basetypes.Edge, len(edges))
	copy(out, edges)
	return out
}

// copyNodes returns a shallow copy of the node slice.
func copyNodes(nodes []*basetypes.Node) []*basetypes.Node {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*basetypes.Node, len(nodes))
	copy(out, nodes)
	return out
}
