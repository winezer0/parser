package basetypes

// ToNodeFromID restores a ToNode and preserves the state encoded by its ID.
func ToNodeFromID(id string) ToNode {
	if id == "" {
		return ToNode{}
	}
	if isCanonicalID(id) {
		return ParseUnifiedNodeID(id)
	}
	return ToNode{ID: id, IsResolved: true}
}
