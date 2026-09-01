package basetypes

// canonicalTestNodeID returns a resolved canonical ID for parser unit tests.
func canonicalTestNodeID(kind NodeKind, name, filePath string) string {
	return ToNode{NodeKind: kind, Name: name, FilePath: filePath, IsResolved: true}.ToNodeID()
}
