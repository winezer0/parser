package javascript

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJSXRenderEdges emits JSX render edges
func (h *JSHandler) emitJSXRenderEdges(parentID string, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageJavaScript, result)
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
		edge := em.Edge(tsemitter.EdgeSpec{From: parentID, To: toNode, Kind: basetypes.EdgeRendersChild, Line: line, Meta: map[string]any{basetypes.MetaChildName: name}})
		edge.Origin = basetypes.OriginASTInferred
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
