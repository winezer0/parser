package basetypes

// MakeEdge 使用 ToNode 创建边。
// 该函数作为语言解析器包的统一边构造入口，避免各包重复实现。
func MakeEdge(from NodeString, toNode ToNode, kind EdgeKind, filePath string, line int) *Edge {
	return &Edge{
		From:       from,
		To:         NodeString(toNode.ToString()),
		Kind:       kind,
		SourceFile: filePath,
		Line:       line,
		ArgCount:   toNode.ArgCount,
	}
}

// MakeEdgeWithMeta 使用 ToNode 创建带元数据的边。
// 该函数作为语言解析器包的统一边构造入口，避免各包重复实现。
func MakeEdgeWithMeta(from NodeString, toNode ToNode, kind EdgeKind, filePath string, line int, meta map[string]any) *Edge {
	edge := MakeEdge(from, toNode, kind, filePath, line)
	edge.Meta = meta
	return edge
}

// GroupEdgesByKey 按 EdgeKey（From/To/Kind/FilePath/Line）对边进行分组。
// 返回值包含所有分组（包含仅 1 条边的分组），分组顺序按“首次出现该 Key”的顺序稳定输出。
// 入参中的 nil 边会被忽略。
func GroupEdgesByKey(edges []*Edge) [][]*Edge {
	groups := make([][]*Edge, 0)
	indexByKey := make(map[EdgeKey]int, len(edges))
	for _, e := range edges {
		if e == nil {
			continue
		}
		k := KeyOf(e)
		if idx, ok := indexByKey[k]; ok {
			groups[idx] = append(groups[idx], e)
			continue
		}
		indexByKey[k] = len(groups)
		groups = append(groups, []*Edge{e})
	}
	return groups
}

// SimilarEdgeGroups 返回“基本相同”的边分组：即 Key 完全相同且数量大于 1 的分组。
// Key 的定义等同于 KeyOf：From/To/Kind/FilePath/Line 相同即视为基本相同。
// 入参中的 nil 边会被忽略。
func SimilarEdgeGroups(edges []*Edge) [][]*Edge {
	all := GroupEdgesByKey(edges)
	out := make([][]*Edge, 0)
	for _, g := range all {
		if len(g) > 1 {
			out = append(out, g)
		}
	}
	return out
}

// DedupEdgesKeepHighestConfidence 对边进行去重，去重键为 EdgeKey（From/To/Kind/FilePath/Line）。
// 当多条边 Key 相同（重复）时，仅保留 Confidence 更高的那条；若 Confidence 相同则保留先出现的那条。
// 返回边的顺序按“首次出现该 Key”的顺序稳定输出。入参中的 nil 边会被忽略。
func DedupEdgesKeepHighestConfidence(edges []*Edge) []*Edge {
	out := make([]*Edge, 0, len(edges))
	indexByKey := make(map[EdgeKey]int, len(edges))
	for _, e := range edges {
		if e == nil {
			continue
		}
		k := KeyOf(e)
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
