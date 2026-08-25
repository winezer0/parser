package basetypes

import sitter "github.com/winezer0/parser/tsitter"

// syntaxNodeIndex stores syntax nodes grouped by grammar node type for one file.
// The index is read-only after construction and remains valid with the parse tree.
type syntaxNodeIndex struct {
	byType map[string][]*sitter.Node
	all    []*sitter.Node
}

// buildSyntaxNodeIndex builds a syntax-node index with one complete AST traversal.
func buildSyntaxNodeIndex(root *sitter.Node) *syntaxNodeIndex {
	index := &syntaxNodeIndex{byType: make(map[string][]*sitter.Node)}
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		index.all = append(index.all, node)
		index.byType[node.Type()] = append(index.byType[node.Type()], node)
		for childIndex := 0; childIndex < int(node.ChildCount()); childIndex++ {
			walk(node.Child(childIndex))
		}
	}
	walk(root)
	return index
}

// All returns all syntax nodes in source order.
func (i *syntaxNodeIndex) All() []*sitter.Node {
	if i == nil {
		return nil
	}
	return i.all
}

// Nodes returns syntax nodes of one type in source order.
func (i *syntaxNodeIndex) Nodes(nodeType string) []*sitter.Node {
	if i == nil {
		return nil
	}
	return i.byType[nodeType]
}
