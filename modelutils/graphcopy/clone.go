// Package graphcopy provides independent copies of parser graph models.
package graphcopy

import "github.com/winezer0/parser/basetypes"

// CloneEdge returns an independently mutable copy of an edge.
func CloneEdge(edge *basetypes.Edge) *basetypes.Edge {
	if edge == nil {
		return nil
	}
	cloned := *edge
	if edge.ArgCount != nil {
		argCount := *edge.ArgCount
		if edge.ArgCount.Max != nil {
			max := *edge.ArgCount.Max
			argCount.Max = &max
		}
		cloned.ArgCount = &argCount
	}
	cloned.Vias = append([]string(nil), edge.Vias...)
	cloned.Meta = CloneMeta(edge.Meta)
	return &cloned
}

// CloneMeta returns a deep copy of supported graph metadata values.
func CloneMeta(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	cloned := make(map[string]any, len(value))
	for key, child := range value {
		cloned[key] = cloneMetaValue(child)
	}
	return cloned
}

func cloneMetaValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return CloneMeta(typed)
	case []any:
		cloned := make([]any, len(typed))
		for index, child := range typed {
			cloned[index] = cloneMetaValue(child)
		}
		return cloned
	case []map[string]any:
		cloned := make([]map[string]any, len(typed))
		for index, child := range typed {
			cloned[index] = CloneMeta(child)
		}
		return cloned
	case []basetypes.CandidateEvidence:
		cloned := append([]basetypes.CandidateEvidence(nil), typed...)
		for index := range cloned {
			cloned[index].Supports = append([]basetypes.CandidateSupport(nil), typed[index].Supports...)
		}
		return cloned
	case []string:
		return append([]string(nil), typed...)
	case map[string]string:
		cloned := make(map[string]string, len(typed))
		for key, child := range typed {
			cloned[key] = child
		}
		return cloned
	default:
		return value
	}
}
