package basetypes

// BuildNodeID 构造节点 ID，统一通过 ToNode 方法生成
func BuildNodeID(filePath string, startLine, startCol int, kind NodeKind, name string) string {
	tn := ToNode{
		FilePath:   filePath,
		Name:       name,
		NodeKind:   kind,
		StartLine:  startLine,
		StartCol:   startCol,
		IsResolved: true,
	}
	return tn.ToNodeID()
}

// BuildParamNodeID 参数专用 ID
func BuildParamNodeID(filePath string, paramLine, paramCol int, paramName, methodName string, pos int) string {
	tn := ToNode{
		FilePath: filePath, Name: paramName, NodeKind: KindParam,
		Method: methodName, StartLine: paramLine, StartCol: paramCol,
		PosIndex: pos, IsResolved: true,
	}
	return tn.ToNodeParamID(methodName, pos)
}

// ParseNodeID 解析节点 ID，委托给 ParseToNode
// 返回 filePath, kind, name, startLine, startCol
// 仅当 ToNode.IsResolved=true 时有意义
func ParseNodeID(id string) (filePath, kind, name string, startLine, startCol int) {
	tn := ParseToNode(id)
	if !tn.IsResolved {
		return
	}
	filePath = tn.FilePath
	kind = string(tn.NodeKind)
	name = tn.Name
	startLine = tn.StartLine
	startCol = tn.StartCol
	return
}

func (n *Node) UpdateQualName(kind NodeKind, name string, meta map[string]any) {
	if recv, ok := meta[MetaReceiver].(string); ok && n.TypeName == "" {
		n.TypeName = recv
	}
	switch kind {
	case KindMethod, KindField, KindEnumMember:
		if n.TypeName != "" {
			n.QualName = n.PkgName + "." + n.TypeName + "." + name
		}
	}
	if n.QualName == "" && n.PkgName != "" {
		n.QualName = n.PkgName + "." + name
	}
}
