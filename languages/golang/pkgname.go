package golang

import "github.com/winezer0/parser/tsitter"

// GetPackageName 从根AST节点提取源码对应的包名
// root: 文件根节点
// src: 源码字节切片
// 返回值：提取到的包名，无package声明则返回空字符串
func GetPackageName(root *tsitter.Node, src []byte) string {
	pkgCap := root.ChildByFieldName("package")
	if pkgCap == nil {
		return ""
	}
	nameNode := pkgCap.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}
