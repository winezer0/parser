package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- JSX render edge logic ---

// emitTSFrameworkJSX visits each indexed callable exactly once for render facts.
func (h *TSHandler) emitTSFrameworkJSX(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.tsFunctionBodies(em, ctx)
	named := make(map[uint32]bool)
	for _, node := range em.Result.FileFactIndex.Functions() {
		if entry, ok := functionBodies.ByID[node.ID]; ok && entry.Body != nil {
			h.emitJSXRenderEdges(node.ID, entry.Body, src, em)
			if entry.Declaration != nil {
				named[entry.Declaration.StartByte()] = true
			}
		}
	}
	hc, _ := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if hc == nil {
		return
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		if entry.Declaration == nil || entry.Body == nil || named[entry.Declaration.StartByte()] || hc.closureSyntaxIDs[entry.Declaration.StartByte()] != ownerID {
			continue
		}
		if tsInsideClassField(entry.Declaration) {
			h.emitJSXRenderEdges(ownerID, entry.Body, src, em)
		}
	}
}

// tsInsideClassField checks whether a closure belongs to a field initializer.
func tsInsideClassField(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "public_field_definition":
			return true
		case "method_definition", "function_declaration":
			return false
		}
	}
	return false
}

// emitJSXRenderEdges emits JSX render edges
func (h *TSHandler) emitJSXRenderEdges(parentID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	if body == nil || parentID == "" {
		return
	}
	seen := make(map[string]int)
	walkTSNodes(body, func(n *sitter.Node) bool {
		if n == nil {
			return false
		}
		if n != body && tsIsNestedJSXCallable(n) {
			return false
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
		return true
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

// tsIsNestedJSXCallable prevents a parent from claiming a nested callable's JSX.
func tsIsNestedJSXCallable(node *sitter.Node) bool {
	switch node.Type() {
	case "function_declaration", "function_expression", "generator_function", "generator_function_declaration", "arrow_function", "method_definition":
		return true
	}
	return false
}

// jsxElementName gets the JSX element name
func jsxElementName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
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
