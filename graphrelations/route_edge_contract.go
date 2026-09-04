package graphrelations

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
)

// ValidateRouteEdgeContracts validates the owner scope of route registration edges.
// It intentionally does not require the source ID to resolve to a local node.
func ValidateRouteEdgeContracts(result *basetypes.ExtractionResult) error {
	if result == nil {
		return nil
	}
	nodes := indexNodes(result.Nodes)
	for index, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits {
			continue
		}
		target, ok := nodes[edge.To]
		if !ok || !isRouteEventNode(target) {
			continue
		}
		if _, valid := NormalizeRouteOwnerID(edge.From); !valid {
			fromKind := basetypes.ToNodeFromID(edge.From).NodeKind
			return fmt.Errorf("edge[%d]: route EdgeEmits from kind %q is not a valid file/function/method scope", index, fromKind)
		}
	}
	return nil
}

func isRouteEventNode(node *basetypes.Node) bool {
	if node == nil || node.Kind != basetypes.KindEvent || node.Meta == nil {
		return false
	}
	eventKind, ok := node.Meta[basetypes.MetaEventKind].(string)
	return ok && (eventKind == basetypes.EventKindRoute || eventKind == basetypes.EventKindRouterFact)
}
