package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- JSX 渲染边逻辑 ---

// emitJSXRenderEdges 发射 JSX 渲染边
func emitJSXRenderEdges(parentID string, body *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil || parentID == "" {
		return
	}
	seen := make(map[string]int)
	langutils2.WalkNodes(body, func(n *sitter.Node) {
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
		edge := basetypes.MakeEdge(basetypes.NodeString(parentID), langutils2.BuildSymbolToNode(name, basetypes.LanguageTypeScript, basetypes.KindType), basetypes.EdgeRendersChild, filePath, line)
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{basetypes.MetaChildName: name}
		result.Edges = append(result.Edges, edge)
	}
}

// jsxElementName 获取 JSX 元素名称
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

// isJSXComponentName 判断是否为组件名称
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
