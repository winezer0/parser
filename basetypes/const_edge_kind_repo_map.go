package basetypes

// CrossRepoKindFor looks up the dedicated cross-repository edge kind for a base edge kind.
// Only function calls, interface implementations, and type inheritance have cross-repository variants.
// This mapping is the global canonical standard used by both parser cross-repository detection and architecture analysis.
// Parameter: base - the original base edge kind.
// Returns:
//
//	EdgeKind - the matching cross-repository edge kind
//	bool - whether a corresponding cross-repository variant exists (true=yes, false=no)
func CrossRepoKindFor(base EdgeKind) (EdgeKind, bool) {
	switch base {
	case EdgeCalls:
		// Function call -> cross-repository call
		return EdgeCrossRepoCalls, true
	case EdgeImplements:
		// Interface implementation -> cross-repository implementation
		return EdgeCrossRepoImplements, true
	case EdgeExtends:
		// Type inheritance or extension -> cross-repository inheritance
		return EdgeCrossRepoExtends, true
	}
	// Other edge kinds do not have a cross-repository variant; return the zero value and a missing flag.
	return "", false
}

// BaseKindForCrossRepo is the reverse mapping of CrossRepoKindFor.
// It converts a cross-repository edge kind back to its original base edge kind.
// If the input is not a cross-repository kind, false indicates no match.
func BaseKindForCrossRepo(kind EdgeKind) (EdgeKind, bool) {
	switch kind {
	case EdgeCrossRepoCalls:
		return EdgeCalls, true
	case EdgeCrossRepoImplements:
		return EdgeImplements, true
	case EdgeCrossRepoExtends:
		return EdgeExtends, true
	}
	return "", false
}

// BaseKindsForCrossRepo returns all base edge kinds that have cross-repository variants.
// It is the global canonical list used directly by cross-repository detection and candidate storage modules.
// This avoids repeated mapping checks and improves execution efficiency.
func BaseKindsForCrossRepo() []EdgeKind {
	return []EdgeKind{EdgeCalls, EdgeImplements, EdgeExtends}
}
