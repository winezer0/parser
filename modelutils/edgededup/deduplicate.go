// Package edgededup normalizes and deduplicates parser graph edges.
package edgededup

import "github.com/winezer0/parser/basetypes"

// Normalize normalizes all edges and removes nil entries from a result.
func Normalize(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	out := result.Edges[:0]
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		edge.NormalizeEdge()
		out = append(out, edge)
	}
	result.ReplaceEdges(out)
}

// DetachPendingDataflowFacts moves unresolved dataflow edges to compact pending facts.
func DetachPendingDataflowFacts(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	out := result.Edges[:0]
	for _, edge := range result.Edges {
		if edge != nil && isPendingDataflowEdge(edge) {
			result.AddPendingDataflowFact(edge)
			continue
		}
		out = append(out, edge)
	}
	result.ReplaceEdges(out)
}

// Deduplicate normalizes and merges duplicate edges in a result.
func Deduplicate(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	Normalize(result)
	index := make(map[string]*basetypes.Edge, len(result.Edges))
	out := result.Edges[:0]
	for _, edge := range result.Edges {
		key := basetypes.StableEdgeSignature(edge)
		if existing := index[key]; existing != nil {
			basetypes.MergeDuplicateEdge(existing, edge)
			continue
		}
		index[key] = edge
		out = append(out, edge)
	}
	result.ReplaceEdges(out)
}

func isPendingDataflowEdge(edge *basetypes.Edge) bool {
	if edge == nil || !basetypes.IsCanonicalUnresolvedTarget(edge.From) {
		return false
	}
	switch edge.Kind {
	case basetypes.EdgeArgOf, basetypes.EdgeReturnsTo, basetypes.EdgeValueFlow:
		return true
	default:
		return false
	}
}
