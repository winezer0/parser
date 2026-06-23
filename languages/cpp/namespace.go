package cpp

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// cppNamespaceMap 记录 using namespace 前缀列表
type cppNamespaceMap []string

// buildCppNamespaceMap 从 AST 根节点收集所有 using namespace 指令
func buildCppNamespaceMap(root *sitter.Node, src []byte) cppNamespaceMap {
	var ns []string
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "using_declaration" {
			content := node.Content(src)
			if !strings.HasPrefix(content, "using namespace ") {
				for i := 0; i < int(node.NamedChildCount()); i++ {
					walk(node.NamedChild(i))
				}
				return
			}
			for i := 0; i < int(node.NamedChildCount()); i++ {
				child := node.NamedChild(i)
				if child != nil && child.Type() == "identifier" {
					name := child.Content(src)
					if name != "" {
						ns = append(ns, name)
					}
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
	return ns
}
