package langutils

import (
	sitter "github.com/winezer0/parser/tsitter"
)

func IntPtr(v int) *int {
	return &v
}

func CountNamedChildren(node *sitter.Node) *int {
	if node == nil {
		return nil
	}
	n := int(node.NamedChildCount())
	return IntPtr(n)
}

func CountFieldNamedChildren(node *sitter.Node, field string) *int {
	if node == nil {
		return nil
	}
	return CountNamedChildren(node.ChildByFieldName(field))
}
