package basetypes

// InitID 根据节点自身字段生成 ID，消除外部 ToNode 预计算的冗余
func (n *Node) InitID() string {
	toNode := ToNode{
		ID:          n.ID,
		FilePath:    n.FilePath,
		Name:        n.Name,
		NodeKind:    n.Kind,
		StartLine:   n.StartLine,
		StartCol:    n.StartCol,
		PkgName:     n.PkgName,
		TypeName:    n.TypeName,
		QualName:    n.QualName,
		Language:    n.Language,
		Ecosys:      n.Ecosys,
		RepoPrefix:  n.RepoPrefix,
		WorkspaceID: n.WorkspaceID,
		ProjectID:   n.ProjectID,
		ArgCount:    n.ArgCount,
		IsResolved:  true,
	}
	n.ID = toNode.InitID()
	return n.ID
}

// NodeID 根据节点自身字段重新生成 ID，消除外部 ToNode 预计算的冗余
func (n *Node) NodeID() string {
	toNode := ToNode{
		ID:          n.ID,
		FilePath:    n.FilePath,
		Name:        n.Name,
		NodeKind:    n.Kind,
		StartLine:   n.StartLine,
		StartCol:    n.StartCol,
		PkgName:     n.PkgName,
		TypeName:    n.TypeName,
		QualName:    n.QualName,
		Language:    n.Language,
		Ecosys:      n.Ecosys,
		RepoPrefix:  n.RepoPrefix,
		WorkspaceID: n.WorkspaceID,
		ProjectID:   n.ProjectID,
		ArgCount:    n.ArgCount,
		IsResolved:  true,
	}
	n.ID = toNode.ToNodeID()
	return n.ID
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
