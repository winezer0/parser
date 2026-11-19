package endpoints

import "github.com/winezer0/parser/basetypes"

// SelectCallOccurrenceMethod selects a unique named structural call at the given position.
func SelectCallOccurrenceMethod(result *basetypes.ExtractionResult, call basetypes.CallFact, method string) string {
	if result == nil || call.Caller == "" || call.CallLine <= 0 || call.CallCol <= 0 || method == "" {
		return ""
	}
	var selected string
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != call.Caller || edge.Line != call.CallLine || edge.SourceCol != call.CallCol {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.SymbolName() != method {
			continue
		}
		if selected != "" && selected != edge.To {
			return ""
		}
		selected = edge.To
	}
	return selected
}

// SelectCallOccurrenceTarget preserves a proven local target before structural endpoint recovery.
func SelectCallOccurrenceTarget(result *basetypes.ExtractionResult, call basetypes.CallFact, fallback basetypes.ToNode) basetypes.ToNode {
	if hasCallableTarget(result, fallback) {
		return fallback
	}
	if target := SelectCallOccurrenceMethod(result, call, fallback.SymbolName()); target != "" {
		return basetypes.ToNodeFromID(target)
	}
	if target := callOccurrenceTarget(result, call); target != "" {
		return basetypes.ToNodeFromID(target)
	}
	return fallback
}

// hasCallableTarget distinguishes an emitted local callable from a legacy unresolved ID.
func hasCallableTarget(result *basetypes.ExtractionResult, target basetypes.ToNode) bool {
	if result == nil || target.ID == "" {
		return false
	}
	node := result.NodeByID(target.ID)
	return node != nil && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure)
}

// callOccurrenceTarget returns a unique structural endpoint at the exact owner and position.
func callOccurrenceTarget(result *basetypes.ExtractionResult, call basetypes.CallFact) string {
	if result == nil || call.Caller == "" || call.CallLine <= 0 || call.CallCol <= 0 {
		return ""
	}
	var target string
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != call.Caller || edge.Line != call.CallLine || edge.SourceCol != call.CallCol {
			continue
		}
		if target != "" && target != edge.To {
			return ""
		}
		target = edge.To
	}
	return target
}
