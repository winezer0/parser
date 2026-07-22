package golang

import (
	"github.com/winezer0/parser/basetypes"
)

// nodesOfKind filters the node list by node type
func nodesOfKind(nodes []*basetypes.Node, kind basetypes.NodeKind) []*basetypes.Node {
	var out []*basetypes.Node
	for _, n := range nodes {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

// edgesOfKind filters the edge list by edge type
func edgesOfKind(edges []*basetypes.Edge, kind basetypes.EdgeKind) []*basetypes.Edge {
	var out []*basetypes.Edge
	for _, e := range edges {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}
