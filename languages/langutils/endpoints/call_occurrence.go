package endpoints

import "github.com/winezer0/parser/basetypes"

// SelectCallOccurrenceMethod selects a unique named structural call at the given position.
func SelectCallOccurrenceMethod(result *basetypes.ExtractionResult, call basetypes.CallFact, method string) basetypes.ToNode {
	if method == "" {
		return basetypes.ToNode{}
	}
	return selectCallOccurrence(result, call, method)
}

// SelectCallOccurrenceTarget preserves a proven local target before structural endpoint recovery.
func SelectCallOccurrenceTarget(result *basetypes.ExtractionResult, call basetypes.CallFact, fallback basetypes.ToNode) basetypes.ToNode {
	if hasCallableTarget(result, fallback) {
		return fallback
	}
	if target := SelectCallOccurrenceMethod(result, call, fallback.SymbolName()); target.ID != "" {
		return target
	}
	if target := selectCallOccurrence(result, call, ""); target.ID != "" {
		return target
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

// selectCallOccurrence returns one endpoint at the exact owner and position, optionally narrowed by name.
func selectCallOccurrence(result *basetypes.ExtractionResult, call basetypes.CallFact, method string) basetypes.ToNode {
	if result == nil || call.Caller == "" || call.CallLine <= 0 || call.CallCol <= 0 {
		return basetypes.ToNode{}
	}
	var selected *basetypes.Edge
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != call.Caller || edge.Line != call.CallLine || edge.SourceCol != call.CallCol {
			continue
		}
		if edge.To == "" || method != "" && result.EdgeTargetIdentity(edge).SymbolName() != method {
			continue
		}
		if selected != nil && selected.To != edge.To {
			return basetypes.ToNode{}
		}
		selected = edge
	}
	return result.EdgeTargetIdentity(selected)
}
