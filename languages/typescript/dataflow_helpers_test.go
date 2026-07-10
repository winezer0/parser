package typescript

import (
	"github.com/winezer0/parser/basetypes"
)

func tsEdgesOfKind(edges []*basetypes.Edge, kind basetypes.EdgeKind) []*basetypes.Edge {
	var out []*basetypes.Edge
	for _, edge := range edges {
		if edge.Kind == kind {
			out = append(out, edge)
		}
	}
	return out
}

func tsFindFieldNodeID(result *basetypes.ExtractionResult, receiver, name string) string {
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField || node.Name != name {
			continue
		}
		if node.Meta[basetypes.MetaReceiver] == receiver {
			return node.ID
		}
	}
	return ""
}

func paramNodeIDs(result *basetypes.ExtractionResult) []string {
	var out []string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam {
			out = append(out, n.ID)
		}
	}
	return out
}

func flowSummary(result *basetypes.ExtractionResult) []string {
	var out []string
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow {
			out = append(out, e.From+" → "+e.To)
		}
	}
	return out
}
