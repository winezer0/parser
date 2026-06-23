package php

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// findChildByType 查找指定类型的子节点
func (h *PhpHandler) findChildByType(node *sitter.Node, typeName string) *sitter.Node {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == typeName {
			return child
		}
	}
	return nil
}
