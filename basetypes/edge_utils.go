package basetypes

// groupEdgesByEdgeKey groups edges by EdgeKey
// (From/To/Kind/FilePath/Line).
// The result includes all groups, including groups with only one edge, and
// preserves the stable order of the first occurrence of each key.
// Nil edges in the input are ignored.
func groupEdgesByEdgeKey(edges []*Edge) [][]*Edge {
	groups := make([][]*Edge, 0)
	indexByKey := make(map[EdgeKey]int, len(edges))
	for _, e := range edges {
		if e == nil {
			continue
		}
		k := EdgeKeyOf(e)
		if idx, ok := indexByKey[k]; ok {
			groups[idx] = append(groups[idx], e)
			continue
		}
		indexByKey[k] = len(groups)
		groups = append(groups, []*Edge{e})
	}
	return groups
}

// SimilarEdgeGroups returns groups of "effectively identical" edges:
// groups whose keys are exactly the same and whose size is greater than 1.
// The key definition matches EdgeKeyOf:
// From/To/Kind/FilePath/Line must all match.
// Nil edges in the input are ignored.
func SimilarEdgeGroups(edges []*Edge) [][]*Edge {
	all := groupEdgesByEdgeKey(edges)
	out := make([][]*Edge, 0)
	for _, g := range all {
		if len(g) > 1 {
			out = append(out, g)
		}
	}
	return out
}

// DedupEdgesKeepHighestConfidence deduplicates edges using EdgeKey
// (From/To/Kind/FilePath/Line).
// When multiple edges share the same key, only the edge with the higher
// Confidence is kept; if Confidence is equal, the first edge is kept.
// The output order preserves the first occurrence of each key.
// Nil edges in the input are ignored.
func DedupEdgesKeepHighestConfidence(edges []*Edge) []*Edge {
	out := make([]*Edge, 0, len(edges))
	indexByKey := make(map[EdgeKey]int, len(edges))
	for _, e := range edges {
		if e == nil {
			continue
		}
		k := EdgeKeyOf(e)
		if idx, ok := indexByKey[k]; ok {
			if out[idx] == nil || e.Confidence > out[idx].Confidence {
				out[idx] = e
			}
			continue
		}
		indexByKey[k] = len(out)
		out = append(out, e)
	}
	return out
}
