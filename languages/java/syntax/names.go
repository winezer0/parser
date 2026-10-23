// Package syntax reads Java declaration syntax without graph or handler dependencies.
package syntax

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// NormalizeTypeName normalizes Java type names by removing generics and array markers
func NormalizeTypeName(t string) string {
	t = strings.TrimSpace(t)
	// Remove array suffix
	t = strings.TrimSuffix(t, "[]")
	// Remove generics
	if idx := strings.Index(t, "<"); idx > 0 {
		t = t[:idx]
	}
	// Skip Java primitive types and common non-class types
	switch t {
	case "int", "long", "short", "byte", "float", "double", "boolean", "char", "void", "var", "String":
		return ""
	}
	if t == "" || (t[0] >= 'a' && t[0] <= 'z') {
		return "" // Skip lowercase type names (primitives)
	}
	return t
}

// EnclosingContainer finds the nearest enclosing container (class/interface/enum)
func EnclosingContainer(node *sitter.Node, containerType string) *sitter.Node {
	if node == nil {
		return nil
	}
	for p := node.Parent(); p != nil; p = p.Parent() {
		if p.Type() == containerType {
			return p
		}
	}
	return nil
}

// EnclosingContainerAny finds the nearest enclosing container matching any type
func EnclosingContainerAny(n *sitter.Node, types ...string) *sitter.Node {
	if n == nil {
		return nil
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		pt := p.Type()
		for _, t := range types {
			if pt == t {
				return p
			}
		}
	}
	return nil
}

// IdentifierName gets the name field content of a node
func IdentifierName(declNode *sitter.Node, src []byte) string {
	if declNode == nil {
		return ""
	}
	nameNode := declNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

// Visibility extracts Java access modifiers
func Visibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return basetypes.VisibilityPackage
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		c := node.Child(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			tok := c.Child(j)
			if tok == nil {
				continue
			}
			switch tok.Type() {
			case "public":
				return basetypes.VisibilityPublic
			case "private":
				return basetypes.VisibilityPrivate
			case "protected":
				return basetypes.VisibilityProtected
			}
		}
	}
	return basetypes.VisibilityPackage
}

// Documentation extracts Java documentation comments
func Documentation(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	// Tree-sitter may attach comments as extras rather than sibling nodes.
	prev := node.PrevSibling()
	if prev != nil && prev.Type() == "comment" && strings.HasPrefix(prev.Content(src), "/**") {
		return prev.Content(src)
	}
	start := int(node.StartByte())
	if start <= 0 || start > len(src) {
		return ""
	}
	prefix := strings.TrimSpace(string(src[:start]))
	if !strings.HasSuffix(prefix, "*/") {
		return ""
	}
	open := strings.LastIndex(prefix, "/**")
	if open >= 0 && !strings.Contains(prefix[open+3:len(prefix)-2], "*/") {
		return prefix[open:]
	}
	return ""
}

// CanonicalTypeRef normalizes a Java type reference
func CanonicalTypeRef(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// Remove generic parameters
	if idx := strings.Index(raw, "<"); idx > 0 {
		raw = raw[:idx]
	}
	// Remove array markers
	raw = strings.TrimSuffix(raw, "[]")
	// Extract simple class name (remove package prefix)
	if idx := strings.LastIndex(raw, "."); idx > 0 {
		raw = raw[idx+1:]
	}
	return raw
}

// ImportMap reads explicit imported spellings without resolving their targets.
func ImportMap(root *sitter.Node, src []byte) map[string]string {
	imports := make(map[string]string)
	for i := 0; i < int(root.NamedChildCount()); i++ {
		c := root.NamedChild(i)
		if c == nil || c.Type() != "import_declaration" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			id := c.NamedChild(j)
			if id == nil || id.Type() != "scoped_identifier" {
				continue
			}
			fullPath := strings.TrimSpace(id.Content(src))
			parts := strings.Split(fullPath, ".")
			simpleName := parts[len(parts)-1]
			if simpleName != "*" {
				imports[simpleName] = fullPath
			}
		}
	}
	return imports
}
