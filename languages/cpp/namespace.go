package cpp

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// cppNamespaceMap records using namespace prefix list  using namespace 
type cppNamespaceMap []string

// buildCppNamespaceMap collects all using namespace directives from the AST root node  AST  using namespace 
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
