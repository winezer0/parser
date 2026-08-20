package graphrelations

import "github.com/winezer0/parser/basetypes"

// DeduplicatePersistedEdges normalizes and deduplicates edges before a graph
// backend persists them. The storage identity intentionally includes source
// location and accepted argument range; two observations at different source
// locations remain distinct edges.
func DeduplicatePersistedEdges(edges []*basetypes.Edge) []*basetypes.Edge {
	if len(edges) < 2 {
		return edges
	}

	positions := make(map[basetypes.EdgeKey]int, len(edges))
	out := make([]*basetypes.Edge, 0, len(edges))
	cloned := make([]bool, 0, len(edges))
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		normalized := normalizedPersistedEdge(edge)
		key := basetypes.EdgeKeyOf(normalized)
		if pos, ok := positions[key]; ok {
			if !cloned[pos] {
				out[pos] = normalizedPersistedEdge(out[pos])
				cloned[pos] = true
			}
			mergePersistedDuplicateEdge(out[pos], normalized)
			continue
		}
		positions[key] = len(out)
		out = append(out, edge)
		cloned = append(cloned, false)
	}
	return out
}

func normalizedPersistedEdge(edge *basetypes.Edge) *basetypes.Edge {
	if edge == nil {
		return nil
	}
	copy := *edge
	if edge.Meta != nil {
		copy.Meta = make(map[string]any, len(edge.Meta))
		for key, value := range edge.Meta {
			copy.Meta[key] = value
		}
	}
	copy.NormalizeEdge()
	copy.Vias = basetypes.NormalizeVias(copy.Vias)
	basetypes.NormalizeEdgeLocation(&copy)
	return &copy
}

// mergePersistedDuplicateEdge keeps the strongest evidence for one storage
// identity while preserving the first edge's stable position.
func mergePersistedDuplicateEdge(existing, incoming *basetypes.Edge) {
	if existing == nil || incoming == nil {
		return
	}
	existing.Vias = basetypes.MergeVias(existing.Vias, incoming.Vias)
	if basetypes.OriginRank(incoming.Origin) > basetypes.OriginRank(existing.Origin) {
		existing.Origin = incoming.Origin
	}
	if incoming.Confidence > existing.Confidence {
		existing.Confidence = incoming.Confidence
		existing.ConfidenceLabel = incoming.ConfidenceLabel
	}
}

type logicalEdgeKey struct {
	from string
	to   string
	kind basetypes.EdgeKind
}

// DedupEdgesByLogicalIdentity deduplicates only the requested edge kinds by
// From + To + Kind. Other edge kinds are preserved unchanged. This is for
// semantic relations whose identity intentionally ignores source location.
func DedupEdgesByLogicalIdentity(edges []*basetypes.Edge, kinds ...basetypes.EdgeKind) []*basetypes.Edge {
	if len(edges) < 2 || len(kinds) == 0 {
		return edges
	}

	wanted := make(map[basetypes.EdgeKind]struct{}, len(kinds))
	for _, kind := range kinds {
		wanted[kind] = struct{}{}
	}
	indexByKey := make(map[logicalEdgeKey]int, len(edges))
	out := make([]*basetypes.Edge, 0, len(edges))
	for _, edge := range edges {
		if edge == nil {
			continue
		}
		if _, ok := wanted[edge.Kind]; !ok {
			out = append(out, edge)
			continue
		}
		key := logicalEdgeKey{from: edge.From, to: edge.To, kind: edge.Kind}
		if pos, ok := indexByKey[key]; ok {
			mergeLogicalDuplicateEdge(out[pos], edge)
			continue
		}
		indexByKey[key] = len(out)
		out = append(out, edge)
	}
	return out
}

// mergeLogicalDuplicateEdge keeps the first logical relation while preserving
// the strongest available evidence from later observations.
func mergeLogicalDuplicateEdge(existing, incoming *basetypes.Edge) {
	if existing == nil || incoming == nil {
		return
	}
	mergePersistedDuplicateEdge(existing, incoming)
}
