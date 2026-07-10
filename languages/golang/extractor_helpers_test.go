package golang

import (
	"github.com/winezer0/parser/basetypes"
)

// nodesOfKind 按节点类型过滤节点列表
func nodesOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) []*basetypes.Node {
	var out []*basetypes.Node
	for _, n := range nodes {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

// edgesOfKind 按边类型过滤边列表
func edgesOfKind(edges []*basetypes.Edge, kind basetypes.EdgeKind) []*basetypes.Edge {
	var out []*basetypes.Edge
	for _, e := range edges {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}
