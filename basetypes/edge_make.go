package basetypes

// MakeEdge 使用 ToNode 创建边。
// 该函数作为语言解析器包的统一边构造入口，避免各包重复实现。
func MakeEdge(from string, fromUID string, toNode ToNode, kind EdgeKind, filePath string, line int) *Edge {
	return &Edge{
		From:       from,
		FromUID:    fromUID,
		To:         toNode.ToString(),
		Kind:       kind,
		SourceFile: filePath,
		Line:       line,
		ArgCount:   toNode.ArgCount,
	}
}

// MakeEdgeWithMeta 使用 ToNode 创建带元数据的边。
// 该函数作为语言解析器包的统一边构造入口，避免各包重复实现。
func MakeEdgeWithMeta(from string, fromUID string, toNode ToNode, kind EdgeKind, filePath string, line int, meta map[string]any) *Edge {
	edge := MakeEdge(from, fromUID, toNode, kind, filePath, line)
	edge.Meta = meta
	return edge
}
