package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- Helper functions ---

// normalizeTypeName normalizes a type name
func normalizeTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, ": ")
	s = strings.TrimPrefix(s, "readonly ")
	if i := strings.Index(s, "["); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "Array<")
	s = strings.TrimSuffix(s, ">")
	return strings.TrimSpace(s)
}

// findEnclosingTSContainer finds the nearest enclosing container (class/interface)
func findEnclosingTSContainer(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	current := node.Parent()
	for current != nil {
		switch current.Type() {
		case "class_declaration", "interface_declaration":
			nameNode := current.ChildByFieldName("name")
			if nameNode != nil {
				return nameNode.Content(src)
			}
		}
		current = current.Parent()
	}
	return ""
}

// findTSTypeNodeInAST finds a class/interface definition node by name from the AST root.
// Returns the node pointer, start line (0-based), start column (0-based), and node kind (KindType/KindInterface).
func findTSTypeNodeInAST(root *sitter.Node, name string, src []byte) (*sitter.Node, int, int, basetypes.NodeKind) {
	if root == nil || name == "" {
		return nil, 0, 0, ""
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		child := root.NamedChild(i)
		if child == nil {
			continue
		}
		var nameNode *sitter.Node
		var kind basetypes.NodeKind
		switch child.Type() {
		case "class_declaration", "type_alias_declaration":
			nameNode = child.ChildByFieldName("name")
			kind = basetypes.KindType
		case "interface_declaration":
			nameNode = child.ChildByFieldName("name")
			kind = basetypes.KindInterface
		default:
			continue
		}
		if nameNode != nil && nameNode.Content(src) == name {
			return child, int(child.StartPoint().Row), int(child.StartPoint().Column), kind
		}
	}
	return nil, 0, 0, ""
}

// funcRange function line range, unified implementation using langutils.FuncRange
type funcRange = langutils.FuncRange

// buildFuncRanges builds a list of function line ranges, delegated to langutils
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

// findEnclosingFunc finds the function containing the given line number, delegated to langutils
func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}

// isTSNodeDefined checks if a node is already defined
func isTSNodeDefined(result *basetypes.ExtractionResult, nodeID string) bool {
	for _, node := range result.Nodes {
		if node.ID == nodeID {
			return true
		}
	}
	return false
}

// extractTSInterfaceMethods extracts the list of interface methods
func extractTSInterfaceMethods(ifaceNode *sitter.Node, src []byte) []string {
	var methods []string
	var body *sitter.Node
	for i := 0; i < int(ifaceNode.NamedChildCount()); i++ {
		child := ifaceNode.NamedChild(i)
		if child.Type() == "interface_body" || child.Type() == "object_type" {
			body = child
			break
		}
	}
	if body == nil {
		return methods
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		switch child.Type() {
		case "method_signature", "property_signature":
			for j := 0; j < int(child.NamedChildCount()); j++ {
				nameNode := child.NamedChild(j)
				if nameNode.Type() == "property_identifier" {
					methods = append(methods, nameNode.Content(src))
					break
				}
			}
		}
	}
	return methods
}

// tsExtractVisibility extracts the visibility modifier (public/private/protected) of a method/property
// for public_field_definition nodes, first check the accessibility_modifier child
// TypeScript class fields default to public when no modifier is present
func tsExtractVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == "accessibility_modifier" {
			return child.Content(src)
		}
	}
	// public_field_definition defaults to public when no accessibility_modifier is present
	if node.Type() == "public_field_definition" {
		return basetypes.VisibilityPublic
	}
	return ""
}

func tsIsStaticMember(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child == nil {
			continue
		}
		if child.Type() == "static" || strings.TrimSpace(child.Content(src)) == "static" {
			return true
		}
	}
	return strings.HasPrefix(strings.TrimSpace(node.Content(src)), "static ")
}
