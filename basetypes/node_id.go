package basetypes

import "strconv"

// InitNodeID generates the strict persisted-node ID from the node's own fields.
// It always recomputes the ID so changes to identity fields cannot leave a stale
// canonical ID in place.
func (t *Node) InitNodeID() string {
	if t == nil {
		return ""
	}
	t.ID = encodePreparedNodeIdentity(t.IdentityTarget())
	return t.ID
}

func (t *Node) NodeID() string {
	if t.ID != "" && (isCanonicalID(t.ID) || t.HasNativeIdentity()) {
		return t.ID
	}
	return t.InitNodeID()
}

// encodePreparedNodeIdentity preserves the encoding of an already prepared compact node.
func encodePreparedNodeIdentity(target ToNode) string {
	if _, err := ParseNativeID(target.ID); err == nil {
		return target.NativeNodeID()
	}
	return target.InitToNodeID()
}

// HasNativeIdentity verifies that a node currently carries its structured compact ID.
func (t *Node) HasNativeIdentity() bool {
	if t == nil {
		return false
	}
	_, err := ParseNativeID(t.ID)
	return err == nil && t.IdentityTarget().NativeNodeID() == t.ID
}

// DerivationAnchor frames a node's identity for derived facts in the same scope.
// The owning node and facts can be re-scoped together without changing the anchor.
func (t *Node) DerivationAnchor() string {
	identity := t.IdentityTarget()
	identity.ScopeID = ""
	var fields canonicalIDFields
	identity.canonicalFields(&fields)
	key := make([]byte, 0, 128)
	for _, field := range fields.values[:fields.count] {
		key = strconv.AppendInt(key, int64(len(field.key)), 10)
		key = append(key, ':')
		key = append(key, field.key...)
		key = strconv.AppendInt(key, int64(len(field.value)), 10)
		key = append(key, ':')
		key = append(key, field.value...)
	}
	return string(key)
}

// IdentityTarget projects the resolved identity from a graph node's own fields.
// The returned arity descriptor is borrowed and must be treated as immutable.
func (t *Node) IdentityTarget() ToNode {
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
		WorkspaceID: t.WorkspaceID,
		RepoPrefix:  t.RepoPrefix,
		ProjectID:   t.ProjectID,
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
