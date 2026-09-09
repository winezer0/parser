package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- JSX render edge logic ---

// emitJSXRenderEdges emits JSX render edges
func (h *TSHandler) emitJSXRenderEdges(parentID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	if body == nil || parentID == "" {
		return
	}
	seen := make(map[string]int)
	langreferences.WalkNodes(body, func(n *sitter.Node) {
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
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageTypeScript, NodeKind: basetypes.KindType, IsResolved: false}
		edge := em.Edge(tsemitter.EdgeSpec{From: parentID, To: toNode, Kind: basetypes.EdgeRendersChild, Line: line, Meta: map[string]any{basetypes.MetaChildName: name}, Origin: basetypes.OriginASTInferred})

		result.AddEdge(edge)
	}
}

// jsxElementName gets the JSX element name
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

// isJSXComponentName determines if the name is a component name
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
