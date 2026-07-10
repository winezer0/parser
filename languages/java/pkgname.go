package java

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// javaPackageName 获取 Java 文件的 package 声明
// Java 的 package 声明是完整的代码级包标识，无需后续处理。
func javaPackageName(root *sitter.Node, src []byte) string {
	for i := 0; i < int(root.NamedChildCount()); i++ {
		c := root.NamedChild(i)
		if c.Type() != "package_declaration" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			id := c.NamedChild(j)
			if t := id.Type(); t == "scoped_identifier" || t == "identifier" {
				return strings.TrimSpace(id.Content(src))
			}
		}
	}
	return ""
}
