package basetypes

// MakeEdge 使用 ToNode 创建边，并额外填充 FromUID。
// 根据 ToNode.IsResolved 自动设置 Origin:
//   - IsResolved=true  → OriginASTResolved (目标已解析到具体节点)
//   - IsResolved=false → OriginASTInferred (目标为未解析占位符)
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

// MakeEdgeWithMeta 使用 ToNode 创建带元数据的边。
// 该函数作为语言解析器包的统一边构造入口，避免各包重复实现。
func MakeEdgeWithMeta(from string, toNode ToNode, kind EdgeKind, filePath string, line int, meta map[string]any) *Edge {
	edge := MakeEdge(from, toNode, kind, filePath, line)
	edge.Meta = meta
	return edge
}
