package basetypes

// UnresolvedCallTargetMatches reports whether a provisional target can identify a resolved call target.
func UnresolvedCallTargetMatches(unresolvedID, resolvedID string) bool {
	if !IsUnresolvedTarget(unresolvedID) || IsUnresolvedTarget(resolvedID) {
		return false
	}
	unresolved, resolved := ToNodeFromID(unresolvedID), ToNodeFromID(resolvedID)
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
