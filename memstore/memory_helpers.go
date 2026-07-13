package memstore

import "github.com/winezer0/parser/basetypes"

// removeNodeFromSlice 从节点切片中移除指定 ID 的节点。
func removeNodeFromSlice(nodes []*basetypes.Node, id string) []*basetypes.Node {
	out := nodes[:0]
	for _, n := range nodes {
		if n != nil && n.ID != id {
			out = append(out, n)
		}
	}
	return out
}

// upsertEdgeByTarget 在出边切片中按（To, Kind）查找并覆盖，不存在则追加。
func upsertEdgeByTarget(edges []*basetypes.Edge, e *basetypes.Edge) []*basetypes.Edge {
	for i, cur := range edges {
		if cur != nil && cur.To == e.To && cur.Kind == e.Kind {
			edges[i] = e
			return edges
		}
	}
	return append(edges, e)
}

// upsertEdgeBySource 在入边切片中按（From, Kind）查找并覆盖，不存在则追加。
func upsertEdgeBySource(edges []*basetypes.Edge, e *basetypes.Edge) []*basetypes.Edge {
	for i, cur := range edges {
		if cur != nil && cur.From == e.From && cur.Kind == e.Kind {
			edges[i] = e
			return edges
		}
	}
	return append(edges, e)
}

// removeEdgeFromSlice 从边切片中删除匹配项。
// fromOrTo 为 true 表示匹配 To，否则匹配 From。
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

// removeEdgeFromSliceBySourceKind 从入边切片中删除指定来源和类型的边。
func removeEdgeFromSliceBySourceKind(edges []*basetypes.Edge, from string, kind basetypes.EdgeKind) []*basetypes.Edge {
	out := edges[:0]
	for _, e := range edges {
		if e != nil && !(e.From == from && e.Kind == kind) {
			out = append(out, e)
		}
	}
	return out
}

// copyEdges 返回边切片的浅拷贝，避免外部修改内部状态。
func copyEdges(edges []*basetypes.Edge) []*basetypes.Edge {
	if len(edges) == 0 {
		return nil
	}
	out := make([]*basetypes.Edge, len(edges))
	copy(out, edges)
	return out
}

// copyNodes 返回节点切片的浅拷贝。
func copyNodes(nodes []*basetypes.Node) []*basetypes.Node {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*basetypes.Node, len(nodes))
	copy(out, nodes)
	return out
}
