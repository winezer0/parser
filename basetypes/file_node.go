package basetypes

// FileNodeSpec 描述文件节点构造输入。
type FileNodeSpec struct {
	Name      string
	FilePath  string
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
	Language  string
	PkgName   string
}

// PrepareFileNode 构造并补齐文件节点。
// 入参 spec 描述文件节点基础字段，pc 为只读解析上下文；返回已带 ID 和上下文字段的文件节点。
func PrepareFileNode(spec FileNodeSpec, pc *ParserContext) *Node {
	node := &Node{
		Kind:      KindFile,
		Name:      spec.Name,
		FilePath:  spec.FilePath,
		StartLine: positiveOrDefault(spec.StartLine, 1),
		StartCol:  spec.StartCol,
		EndLine:   spec.EndLine,
		EndCol:    spec.EndCol,
		Language:  spec.Language,
		PkgName:   spec.PkgName,
	}
	ApplyParserContextToNode(node, pc)
	node.ID = ToNodeIDWithContext(ToNode{
		NodeKind:   node.Kind,
		Name:       node.Name,
		FilePath:   node.FilePath,
		StartLine:  node.StartLine,
		StartCol:   node.StartCol,
		Language:   node.Language,
		PkgName:    node.PkgName,
		IsResolved: true,
	}, pc)
	node.UpdateQualName(node.Name, node.Kind)
	return node
}

func positiveOrDefault(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}
