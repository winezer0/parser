package golang

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv maps variable names to inferred type names, maintained at the file level
type typeEnv map[string]string

// normalizeGoTypeName normalizes Go type name
// "*pkg.Foo" → "Foo", "[]*Foo" → "Foo", "map[K]V" → ""
func normalizeGoTypeName(t string) string {
	t = strings.TrimSpace(t)
	// Remove array/slice prefix
	t = strings.TrimPrefix(t, "[]")
	if strings.HasPrefix(t, "[") {
		if end := strings.Index(t, "]"); end >= 0 {
			t = t[end+1:]
		}
	}
	// Skip map/chan/func types
	if strings.HasPrefix(t, "map[") || strings.HasPrefix(t, "chan ") || strings.HasPrefix(t, "func(") {
		return ""
	}
	// Remove pointer prefix
	t = strings.TrimPrefix(t, "*")
	// Preserve the last segment of the package qualified name
	if i := strings.LastIndex(t, "."); i >= 0 {
		t = t[i+1:]
	}
	// Remove generic parameters
	if i := strings.Index(t, "["); i >= 0 {
		t = t[:i]
	}
	// Skip Go basic types
	switch t {
	case "string", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "complex64", "complex128",
		"bool", "byte", "rune", "error", "any":
		return ""
	}
	if t == "" {
		return ""
	}
	return t
}

// inferTypeFromGoExpr infers type from RHS of short variable declaration
// Supports compound literals, pointer compound literals, qualified compound literals, and constructor conventions
func inferTypeFromGoExpr(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "expression_list":
		if node.NamedChildCount() == 1 {
			return inferTypeFromGoExpr(node.NamedChild(0), src)
		}
	case "composite_literal":
		return compositeLiteralType(node, src)
	case "unary_expression":
		// &Foo{...} — The operator is "&" (the first child) and the operand is a compound literal
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() == "composite_literal" {
				return compositeLiteralType(c, src)
			}
		}
	case "call_expression":
		// Constructor convention: NewFoo(...) → Foo
		fn := node.ChildByFieldName("function")
		if fn == nil {
			return ""
		}
		var callName string
		switch fn.Type() {
		case "identifier":
			callName = fn.Content(src)
		case "selector_expression":
			field := fn.ChildByFieldName("field")
			if field != nil {
				callName = field.Content(src)
			}
		}
		if strings.HasPrefix(callName, "New") && len(callName) > 3 {
			return callName[3:]
		}
	}
	return ""
}

// compositeLiteralType returns the type name of the composite literal
func compositeLiteralType(lit *sitter.Node, src []byte) string {
	t := lit.ChildByFieldName("type")
	if t == nil {
		return ""
	}
	switch t.Type() {
	case "type_identifier":
		return t.Content(src)
	case "qualified_type":
		nameNode := t.ChildByFieldName("name")
		if nameNode != nil {
			return nameNode.Content(src)
		}
	case "pointer_type":
		for i := 0; i < int(t.NamedChildCount()); i++ {
			c := t.NamedChild(i)
			if c != nil && c.Type() == "type_identifier" {
				return c.Content(src)
			}
		}
	}
	return ""
}
