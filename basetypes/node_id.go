package basetypes

// CanonicalizeID generates the strict persisted-node ID from the node's own fields.
// It always recomputes the ID so changes to identity fields cannot leave a stale
// canonical ID in place.
func (n *Node) CanonicalizeID() string {
	if n == nil {
		return ""
	}
	n.ID = n.identityToNode().InitID()
	return n.ID
}

// InitID is the compatibility entry point for canonicalizing a persisted node.
func (n *Node) InitID() string {
	return n.CanonicalizeID()
}

// NodeID is kept for compatibility with callers that use it as a mutating ID
// initializer. New code should prefer CanonicalizeID or InitID.
func (n *Node) NodeID() string {
	return n.CanonicalizeID()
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
