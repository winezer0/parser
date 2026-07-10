package kotlin

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// kotlinPackageName 从根 AST 节点提取 Kotlin 的 package 声明
// Kotlin 的 package 声明与 Java 类似，是完整的代码级包标识。
// TODO 后续可能处理 kotlin 文件中多个 package 声明的问题
func kotlinPackageName(root *sitter.Node, src []byte) string {
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil || (child.Type() != "package_declaration" && child.Type() != "package_header") {
			continue
		}
		if nameNode := child.ChildByFieldName("name"); nameNode != nil {
			return strings.TrimSpace(nameNode.Content(src))
		}
	}
	return ""
}
