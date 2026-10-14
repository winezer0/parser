package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// tsStaticStringArg returns an exact string literal without escape decoding.
func tsStaticStringArg(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "string" {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil || child.Type() != "string_fragment" {
			return ""
		}
	}
	raw := node.Content(src)
	if len(raw) < 2 || (raw[0] != '\'' && raw[0] != '"') || raw[len(raw)-1] != raw[0] || strings.Contains(raw, "\\") {
		return ""
	}
	return raw[1 : len(raw)-1]
}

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

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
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
