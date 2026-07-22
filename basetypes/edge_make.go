package basetypes

// MakeEdge creates an edge from a ToNode and fills the remaining edge fields.
// Origin is derived automatically from ToNode.IsResolved:
//   - IsResolved=true  -> OriginASTResolved (the target was resolved to a concrete node)
//   - IsResolved=false -> OriginASTInferred (the target is an unresolved placeholder)
func MakeEdge(from string, toNode ToNode, kind EdgeKind, filePath string, line int) *Edge {
	origin := OriginASTResolved
	if !toNode.IsResolved {
		origin = OriginASTInferred
	}
	return &Edge{
		From:       from,
		To:         toNode.ToNodeID(),
		Kind:       kind,
		SourceFile: filePath,
		Line:       line,
		ArgCount:   toNode.ArgCount,
		Origin:     origin,
	}
}

// MakeEdgeWithMeta creates an edge from a ToNode and attaches metadata.
// This function serves as the shared edge-construction entry point for parser packages
// to avoid duplicated implementations across language parsers.
func MakeEdgeWithMeta(from string, toNode ToNode, kind EdgeKind, filePath string, line int, meta map[string]any) *Edge {
	edge := MakeEdge(from, toNode, kind, filePath, line)
	edge.Meta = meta
	return edge
}
