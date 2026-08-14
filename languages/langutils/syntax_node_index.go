package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// SyntaxNodeIndexKey identifies the shared syntax-node index in HandlerCtx.
const SyntaxNodeIndexKey = "syntaxNodeIndex"

// SyntaxNodeIndex stores syntax nodes grouped by grammar node type for one file.
// The index is read-only after construction and remains valid with the parse tree.
type SyntaxNodeIndex struct {
	byType map[string][]*sitter.Node
	all    []*sitter.Node
}

// BuildSyntaxNodeIndex builds a syntax-node index with one complete AST traversal.
func BuildSyntaxNodeIndex(root *sitter.Node) *SyntaxNodeIndex {
	index := &SyntaxNodeIndex{byType: make(map[string][]*sitter.Node)}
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

// All returns all syntax nodes in source traversal order.
func (i *SyntaxNodeIndex) All() []*sitter.Node {
	if i == nil {
		return nil
	}
	return i.all
}

// Nodes returns syntax nodes of one type in source order.
func (i *SyntaxNodeIndex) Nodes(nodeType string) []*sitter.Node {
	if i == nil {
		return nil
	}
	return i.byType[nodeType]
}

// GetSyntaxNodeIndex returns the cached syntax-node index or builds it lazily.
func GetSyntaxNodeIndex(ctx *basetypes.HandlerCtx, root *sitter.Node) *SyntaxNodeIndex {
	if ctx != nil {
		if index, ok := basetypes.GetTyped[SyntaxNodeIndex](ctx, SyntaxNodeIndexKey); ok && index != nil {
			return index
		}
	}
	index := BuildSyntaxNodeIndex(root)
	if ctx != nil {
		ctx.Set(SyntaxNodeIndexKey, index)
	}
	return index
}
