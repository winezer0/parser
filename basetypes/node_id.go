package basetypes

// InitNodeID generates the strict persisted-node ID from the node's own fields.
// It always recomputes the ID so changes to identity fields cannot leave a stale
// canonical ID in place.
func (t *Node) InitNodeID() string {
	if t == nil {
		return ""
	}
	t.ID = t.identityToNode().InitToNodeID()
	return t.ID
}

func (t *Node) NodeID() string {
	if t.ID != "" && isCanonicalID(t.ID) {
		return t.ID
	}
	return t.InitNodeID()
}

func (t *Node) identityToNode() ToNode {
	return ToNode{
		ID:          t.ID,
		FilePath:    t.FilePath,
		Name:        t.Name,
		NodeKind:    t.Kind,
		StartLine:   t.StartLine,
		StartCol:    t.StartCol,
		PkgName:     t.PkgName,
		SystemLayer: t.SystemLayer,
		TypeName:    t.TypeName,
		QualName:    t.QualName,
		Language:    t.Language,
		Ecosys:      t.Ecosys,
		Version:     t.Version,
		ScopeID:     t.ScopeID,
		ArgCount:    t.ArgCount,
		IsResolved:  true,
	}
}

func (t *Node) UpdateQualName(name string, kind NodeKind) {
	switch kind {
	case KindMethod, KindField, KindEnumMember:
		if t.TypeName != "" {
			t.QualName = t.PkgName + "." + t.TypeName + "." + name
		}
	}
	if t.QualName == "" && t.PkgName != "" {
		t.QualName = t.PkgName + "." + name
	}
}
