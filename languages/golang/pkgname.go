package golang

import "github.com/winezer0/parser/tsitter"

// GetPackageName 从根AST节点提取源码对应的包名
// root: 文件根节点
// src: 源码字节切片
// 返回值：提取到的包名，无package声明则返回空字符串
func GetPackageName(root *tsitter.Node, src []byte) string {
	if root == nil {
		return ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil || child.Type() != "package_clause" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil && child.NamedChildCount() > 0 {
			nameNode = child.NamedChild(0)
		}
		if nameNode != nil {
			return nameNode.Content(src)
		}
		return ""
	}
	return ""
}
