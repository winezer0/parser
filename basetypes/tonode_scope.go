package basetypes

// RescopeToNodeID rebuilds a canonical ToNode ID with a new scope while
// preserving every extension encoded in the original ID, including Method,
// ImportType, Alias, and Version. Non-canonical IDs return an empty string.
func RescopeToNodeID(id, scopeID string) string {
	toNode := ParseToNode(id)
	if toNode.ID == "" {
		return ""
	}
	toNode.ID = ""
	toNode.ScopeID = scopeID
	return toNode.InitID()
}
