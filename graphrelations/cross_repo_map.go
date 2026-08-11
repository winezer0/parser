package graphrelations

import "github.com/winezer0/parser/basetypes"

// CrossRepoKindFor looks up the dedicated cross-repository edge kind for a base edge kind.
// Only function calls, interface implementations, and type inheritance have cross-repository variants.
// This mapping is the global canonical standard used by both parser cross-repository detection and architecture analysis.
// Parameter: base - the original base edge kind.
// Returns:
//
//	EdgeKind - the matching cross-repository edge kind
//	bool - whether a corresponding cross-repository variant exists (true=yes, false=no)
func CrossRepoKindFor(base basetypes.EdgeKind) (basetypes.EdgeKind, bool) {
	switch base {
	case basetypes.EdgeCalls:
		// Function call -> cross-repository call
		return basetypes.EdgeCrossRepoCalls, true
	case basetypes.EdgeImplements:
		// Interface implementation -> cross-repository implementation
		return basetypes.EdgeCrossRepoImplements, true
	case basetypes.EdgeExtends:
		// Type inheritance or extension -> cross-repository inheritance
		return basetypes.EdgeCrossRepoExtends, true
	}
	// Other edge kinds do not have a cross-repository variant; return the zero value and a missing flag.
	return "", false
}

// BaseKindForCrossRepo is the reverse mapping of CrossRepoKindFor.
// It converts a cross-repository edge kind back to its original base edge kind.
// If the input is not a cross-repository kind, false indicates no match.
func BaseKindForCrossRepo(kind basetypes.EdgeKind) (basetypes.EdgeKind, bool) {
	switch kind {
	case basetypes.EdgeCrossRepoCalls:
		return basetypes.EdgeCalls, true
	case basetypes.EdgeCrossRepoImplements:
		return basetypes.EdgeImplements, true
	case basetypes.EdgeCrossRepoExtends:
		return basetypes.EdgeExtends, true
	}
	return "", false
}

// BaseKindsForCrossRepo returns all base edge kinds that have cross-repository variants.
// It is the global canonical list used directly by cross-repository detection and candidate storage modules.
// This avoids repeated mapping checks and improves execution efficiency.
func BaseKindsForCrossRepo() []basetypes.EdgeKind {
	return []basetypes.EdgeKind{basetypes.EdgeCalls, basetypes.EdgeImplements, basetypes.EdgeExtends}
}
