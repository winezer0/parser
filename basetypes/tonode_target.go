package basetypes

// ToNodeFromID restores a ToNode only from the current canonical ID format.
// Non-canonical IDs are rejected instead of being carried through as opaque
// legacy identities.
func ToNodeFromID(id string) ToNode {
	if id == "" {
		return ToNode{}
	}
	if isCanonicalID(id) {
		return ParseUnifiedNodeID(id)
	}
	return ToNode{}
}
