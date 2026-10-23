package syntax

import sitter "github.com/winezer0/parser/tsitter"

// Walk visits named descendants in source order, pruning children when visit returns false.
func Walk(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		Walk(node.NamedChild(i), fn)
	}
}

// IsFunctionDeclaration reports whether node declares a Java method or constructor.
func IsFunctionDeclaration(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	return node.Type() == "method_declaration" || node.Type() == "constructor_declaration"
}
