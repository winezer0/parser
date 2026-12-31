package basetypes

// UnresolvedCallTargetMatches reports whether a provisional target can identify a resolved call target.
func UnresolvedCallTargetMatches(unresolvedID, resolvedID string) bool {
	return ToNodeFromID(unresolvedID).MatchesResolvedCallTarget(ToNodeFromID(resolvedID))
}

// MatchesResolvedCallTarget checks a provisional callable against a resolved declaration.
func (unresolved ToNode) MatchesResolvedCallTarget(resolved ToNode) bool {
	if unresolved.IsResolved || !resolved.IsResolved {
		return false
	}
	if unresolved.NodeKind == "" || unresolved.NodeKind != resolved.NodeKind ||
		unresolved.SymbolName() == "" || unresolved.SymbolName() != resolved.SymbolName() {
		return false
	}
	return compatibleKnownTargetField(unresolved.PkgName, resolved.PkgName) &&
		compatibleKnownTargetField(unresolved.Language, resolved.Language) &&
		compatibleKnownTargetField(unresolved.TypeName, resolved.TypeName) &&
		compatibleKnownTargetField(unresolved.ScopeID, resolved.ScopeID)
}

func compatibleKnownTargetField(left, right string) bool {
	return left == "" || right == "" || left == right
}
