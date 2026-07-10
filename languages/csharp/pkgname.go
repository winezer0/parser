package csharp

import (
	"github.com/winezer0/parser/tsitter"
)

// csharpNamespaceName 从根 AST 节点提取 C# 的 namespace 声明
// C# 的 namespace 是代码级的包标识。
// TODO 后续处理嵌套 namespace（namespace A.B.C）展开为全路径
func csharpNamespaceName(root *tsitter.Node, src []byte) string {
	if root == nil {
		return ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "namespace_declaration" {
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				return nameNode.Content(src)
			}
		}
	}
	return ""
}
