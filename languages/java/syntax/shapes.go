package syntax

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// FormalParameters reads Java declaration syntax.
func FormalParameters(methodNode *sitter.Node) *sitter.Node {
	return methodNode.ChildByFieldName("parameters")
}

// ParameterDeclaredType reads Java declaration syntax.
func ParameterDeclaredType(decl *sitter.Node, src []byte) string {
	if decl == nil {
		return ""
	}
	typeRaw := ""
	if ty := decl.ChildByFieldName("type"); ty != nil {
		typeRaw = strings.TrimSpace(ty.Content(src))
	}
	if decl.Type() == "spread_parameter" && typeRaw == "" {
		for i := 0; i < int(decl.NamedChildCount()); i++ {
			child := decl.NamedChild(i)
			if child != nil && (child.Type() == "type_identifier" || child.Type() == "generic_type" || child.Type() == "array_type") {
				typeRaw = strings.TrimSpace(child.Content(src))
				break
			}
		}
	}
	if dimensions := decl.ChildByFieldName("dimensions"); dimensions != nil {
		typeRaw += strings.Join(strings.Fields(dimensions.Content(src)), "")
	}
	return typeRaw
}

// ReturnTypeRaw reads Java declaration syntax.
func ReturnTypeRaw(methodNode *sitter.Node, src []byte) string {
	if rt := methodNode.ChildByFieldName("type"); rt != nil {
		raw := strings.TrimSpace(rt.Content(src))
		if dimensions := methodNode.ChildByFieldName("dimensions"); dimensions != nil {
			raw += strings.Join(strings.Fields(dimensions.Content(src)), "")
		}
		return raw
	}
	return ""
}

// ParentClass reads Java declaration syntax.
func ParentClass(classNode *sitter.Node, src []byte) string {
	if classNode == nil {
		return ""
	}
	superclass := classNode.ChildByFieldName("superclass")
	if superclass == nil {
		return ""
	}
	for i := 0; i < int(superclass.NamedChildCount()); i++ {
		child := superclass.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier":
			return child.Content(src)
		case "generic_type", "scoped_type_identifier":
			text := strings.TrimSpace(child.Content(src))
			if idx := strings.IndexAny(text, "<"); idx > 0 {
				text = text[:idx]
			}
			return text
		}
	}
	return ""
}

// ParameterName reads a formal or inferred parameter name.
func ParameterName(decl *sitter.Node, src []byte) string {
	if decl == nil {
		return ""
	}
	if decl.Type() == "identifier" {
		return decl.Content(src)
	}
	if n := decl.ChildByFieldName("name"); n != nil {
		return n.Content(src)
	}
	for j := 0; j < int(decl.NamedChildCount()); j++ {
		c := decl.NamedChild(j)
		if c == nil {
			continue
		}
		if c.Type() == "identifier" {
			return c.Content(src)
		}
		if c.Type() == "variable_declarator" {
			if vn := c.ChildByFieldName("name"); vn != nil {
				return vn.Content(src)
			}
		}
	}
	return ""
}
