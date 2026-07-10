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

func (n *Node) UpdateQualName(name string, kind NodeKind) {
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
