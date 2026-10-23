package syntax

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// ConstructedType infers type from a new expression
func ConstructedType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	// Look for type child node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "type_identifier" {
			return c.Content(src)
		}
		if c.Type() == "generic_type" {
			if c.NamedChildCount() > 0 {
				return c.NamedChild(0).Content(src)
			}
		}
	}
	return ""
}

// ConstructedReceiverType keeps only a directly constructed receiver's type.
func ConstructedReceiverType(node *sitter.Node, src []byte) string {
	for node != nil && node.Type() == "parenthesized_expression" {
		node = node.NamedChild(0)
	}
	if node == nil || node.Type() != "object_creation_expression" {
		return ""
	}
	return ConstructedType(node, src)
}

// StringLiteralText gets the text content of a string literal
func StringLiteralText(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	// Remove quotes
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		return text[1 : len(text)-1]
	}
	return text
}

// IsStaticFinal checks if a field is static final
func IsStaticFinal(decl *sitter.Node, src []byte) bool {
	if decl == nil {
		return false
	}
	hasStatic, hasFinal := false, false
	for i := 0; i < int(decl.ChildCount()); i++ {
		c := decl.Child(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			switch c.Child(j).Type() {
			case "static":
				hasStatic = true
			case "final":
				hasFinal = true
			}
		}
	}
	return hasStatic && hasFinal
}

// StaticFinalStringValue extracts the string value of a static final String field
func StaticFinalStringValue(decl *sitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	if !IsStaticFinal(decl, src) {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "variable_declarator" {
			continue
		}
		if val := c.ChildByFieldName("value"); val != nil && val.Type() == "string_literal" {
			return StringLiteralText(val, src), true
		}
	}
	return "", false
}

// MethodIsStatic reports whether a method has a static modifier.
func MethodIsStatic(methodNode *sitter.Node, src []byte) bool {
	if methodNode == nil {
		return false
	}
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		child := methodNode.NamedChild(i)
		if child != nil && child.Type() == "modifiers" && strings.Contains(child.Content(src), "static") {
			return true
		}
	}
	return false
}

// MethodHasAnnotation checks if a method has a specific annotation
func MethodHasAnnotation(methodNode *sitter.Node, src []byte, name string) bool {
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			m := c.NamedChild(j)
			if m == nil {
				continue
			}
			if m.Type() != "marker_annotation" && m.Type() != "annotation" {
				continue
			}
			nameNode := m.ChildByFieldName("name")
			if nameNode != nil && nameNode.Content(src) == name {
				return true
			}
		}
	}
	return false
}
