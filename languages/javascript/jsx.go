package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJSXRenderEdges emits JSX render edges
func (h *JSHandler) emitJSXRenderEdges(parentID string, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if body == nil || parentID == "" {
		return
	}
	seen := make(map[string]int)
	langutils.WalkNodes(body, func(n *sitter.Node) {
		if n == nil {
			return
		}
		switch n.Type() {
		case "jsx_element":
			opening := n.NamedChild(0)
			if opening != nil && opening.Type() == "jsx_opening_element" {
				if name := jsxElementName(opening, src); name != "" {
					if _, dup := seen[name]; !dup {
						seen[name] = int(n.StartPoint().Row) + 1
					}
				}
			}
		case "jsx_self_closing_element":
			if name := jsxElementName(n, src); name != "" {
				if _, dup := seen[name]; !dup {
					seen[name] = int(n.StartPoint().Row) + 1
				}
			}
		}
	})
	for name, line := range seen {
		if !isJSXComponentName(name) {
			continue
		}
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageJavaScript, NodeKind: basetypes.KindType, IsResolved: false}
		edge := basetypes.MakeEdge(parentID, toNode, basetypes.EdgeRendersChild, filePath, line)
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{basetypes.MetaChildName: name}
		result.AddEdge(edge)
	}
}

func jsxElementName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && (c.Type() == "identifier" || c.Type() == "member_expression" || c.Type() == "nested_identifier") {
				nameNode = c
				break
			}
		}
	}
	if nameNode == nil {
		return ""
	}
	switch nameNode.Type() {
	case "identifier":
		return nameNode.Content(src)
	case "member_expression", "nested_identifier":
		return strings.TrimSpace(nameNode.Content(src))
	}
	return ""
}

func isJSXComponentName(name string) bool {
	if name == "" {
		return false
	}
	if strings.Contains(name, ".") {
		return true
	}
	first := name[0]
	return first >= 'A' && first <= 'Z'
}

// findJSFuncBody gets the function body based on the node
func findJSFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	var walk func(*sitter.Node) *sitter.Node
	walk = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		if body := node.ChildByFieldName("body"); body != nil {
			// Arrow function with expression body or block body
			if body.Type() == "statement_block" || body.Type() == "expression" {
				return body
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := walk(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	// Find function definitions matching row ranges from the root node
	var findDecl func(*sitter.Node) *sitter.Node
	findDecl = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		startLine := int(node.StartPoint().Row) + 1
		endLine := int(node.EndPoint().Row) + 1
		if startLine == n.StartLine && endLine == n.EndLine {
			return walk(node)
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := findDecl(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	return findDecl(root)
}
