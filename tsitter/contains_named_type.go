package tsitter

// ContainsNamedType reports whether a named syntax subtree contains a node type.
func ContainsNamedType(node *Node, kind string) bool {
	if node == nil {
		return false
	}
	if node.Type() == kind {
		return true
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if ContainsNamedType(node.NamedChild(i), kind) {
			return true
		}
	}
	return false
}
