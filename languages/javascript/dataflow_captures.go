package javascript

import "github.com/winezer0/parser/basetypes"

// jsCapturedBindings uses only explicit closure capture facts, preserving local shadowing.
func jsCapturedBindings(result *basetypes.ExtractionResult) map[string]map[string][]string {
	bindings := map[string]map[string][]string{}
	if result == nil {
		return bindings
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCaptures {
			continue
		}
		node := result.NodeByID(edge.To)
		if node == nil || node.Name == "" {
			continue
		}
		if bindings[edge.From] == nil {
			bindings[edge.From] = map[string][]string{}
		}
		bindings[edge.From][node.Name] = append(bindings[edge.From][node.Name], node.ID)
	}
	return bindings
}
