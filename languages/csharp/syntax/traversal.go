package syntax

import sitter "github.com/winezer0/parser/tsitter"

// Walk traverses AST nodes, and does not enter child nodes when fn returns false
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
