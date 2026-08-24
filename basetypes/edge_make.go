package basetypes

// MakeEdge creates an edge from a ToNode and fills the remaining edge fields.
// Origin is derived automatically from ToNode.IsResolved:
//   - IsResolved=true  -> OriginASTResolved (the target was resolved to a concrete node)
//   - IsResolved=false -> OriginASTInferredFallback (the target is an unresolved placeholder)
func MakeEdge(from string, toNode ToNode, kind EdgeKind, filePath string, line int) *Edge {
	origin := OriginASTResolved
	if !toNode.IsResolved {
		origin = OriginASTInferredFallback
	}
	meta := map[string]any(nil)
	if !toNode.IsResolved {
		meta = map[string]any{
			MetaSynthetic:      true,
			MetaSpeculative:    true,
			MetaResolverReason: ResolverReasonUnresolvedTarget,
		}
	}
	return &Edge{
		From:       from,
		To:         toNode.ToNodeID(),
		Kind:       kind,
		SourceFile: filePath,
		Line:       line,
		ArgCount:   toNode.ArgCount,
		Origin:     origin,
		Meta:       meta,
	}
}

// MakeEdgeWithMeta creates an edge from a ToNode and attaches metadata.
// This function serves as the shared edge-construction entry point for parser packages
// to avoid duplicated implementations across language parsers.
func MakeEdgeWithMeta(from string, toNode ToNode, kind EdgeKind, filePath string, line int, meta map[string]any) *Edge {
	edge := MakeEdge(from, toNode, kind, filePath, line)
	if len(meta) == 0 {
		return edge
	}
	if edge.Meta == nil {
		edge.Meta = make(map[string]any, len(meta))
	}
	for key, value := range meta {
		edge.Meta[key] = value
	}
	return edge
}
