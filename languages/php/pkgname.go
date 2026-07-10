package php

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// phpPackageName 从根 AST 节点提取 PHP 的 namespace 声明
// PHP 的 namespace 是代码级的包标识。
// TODO 后续可能需要在 php 文件中找到 namespace 定义的路径用于规范化展示
func phpPackageName(root *sitter.Node, src []byte) string {
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil || child.Type() != "namespace_definition" {
			continue
		}
		if nameNode := child.ChildByFieldName("name"); nameNode != nil {
			return nameNode.Content(src)
		}
	}
	return ""
}
