package basetypes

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
