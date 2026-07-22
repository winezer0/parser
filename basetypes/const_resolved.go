package basetypes

import "strings"

const (
	// ResolvedNode is the canonical prefix for resolved node IDs.
	ResolvedNode       = "NODE"
	ResolvedNodePrefix = ResolvedNode + "::"
	// UnresolvedNode is the canonical prefix for unresolved node IDs.
	UnresolvedNode       = "UNRS"
	UnresolvedNodePrefix = UnresolvedNode + "::"
)

// IsResolvedTarget reports whether id is a canonical resolved ToNode ID.
func IsResolvedTarget(id string) bool {
	target := ParseUnifiedNodeID(id)
	return target.ID != "" && target.IsResolved
}

// IsCanonicalUnresolvedTarget reports whether id is a canonical unresolved ToNode ID.
func IsCanonicalUnresolvedTarget(id string) bool {
	target := ParseUnifiedNodeID(id)
	return target.ID != "" && !target.IsResolved
}

func IsUnresolvedTarget(id string) bool {
	return strings.HasPrefix(id, UnresolvedNodePrefix)
}

// UnresolvedName extracts the original symbol name from an unresolved target ID.
// It parses the canonical unified format and returns the Name field.
func UnresolvedName(id string) string {
	if strings.HasPrefix(id, UnresolvedNodePrefix) {
		return ParseUnifiedNodeID(id).Name
	}
	return ""
}
