package basetypes

// InitNodeID generates the strict persisted-node ID from the node's own fields.
// It always recomputes the ID so changes to identity fields cannot leave a stale
// canonical ID in place.
func (n *Node) InitNodeID() string {
	if n == nil {
		return ""
	}
	n.ID = n.identityToNode().InitToNodeID()
	return n.ID
}

func (t *Node) NodeID() string {
	if t.ID != "" && isCanonicalID(t.ID) {
		return t.ID
	}
	return t.InitNodeID()
}

func (n *Node) identityToNode() ToNode {
	return ToNode{
		ID:          n.ID,
		FilePath:    n.FilePath,
		Name:        n.Name,
		NodeKind:    n.Kind,
		StartLine:   n.StartLine,
		StartCol:    n.StartCol,
		PkgName:     n.PkgName,
		SystemLayer: n.SystemLayer,
		TypeName:    n.TypeName,
		QualName:    n.QualName,
		Language:    n.Language,
		Ecosys:      n.Ecosys,
		Version:     n.Version,
		ScopeID:     n.ScopeID,
		ArgCount:    n.ArgCount,
		IsResolved:  true,
	}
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
