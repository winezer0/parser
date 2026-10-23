package declarations

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// IsConst reports whether a property declares a constant.
func IsConst(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	text := node.Content(src)
	return strings.Contains(text, "const val ")
}

// PropertyType extracts the explicitly declared property type.
func PropertyType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	idx := strings.Index(text, ":")
	if idx < 0 {
		return ""
	}
	tail := strings.TrimSpace(text[idx+1:])
	for _, sep := range []string{"=", " by ", "{", "\n"} {
		if end := strings.Index(tail, sep); end >= 0 {
			tail = tail[:end]
		}
	}
	return strings.TrimSpace(tail)
}

// IsMember checks whether the function_declaration node is nested inside class_body.
// Methods inside class_body are emitted as KindMethod by emitMethod. This function prevents emitFunction from emitting duplicate KindFunction nodes.
// The same mode as Rust's isInsideImpl: traverse the parent node upwards and return true when encountering class_body;
// Stops and returns false when encountering another function_declaration (nested local function) or source_file.
func IsMember(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	for p := node.Parent(); p != nil; p = p.Parent() {
		switch p.Type() {
		case "class_body":
			return true
		case "function_declaration":
			// Nested local function - stop, not class method
			return false
		case "source_file":
			return false
		}
	}
	return false
}

// ConstLiteralValue extracts a string or numeric literal value from a Kotlin const val declaration
func ConstLiteralValue(decl *sitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		child := decl.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "variable_declaration", "modifiers", "binding_pattern_kind", "type_parameters", "getter", "setter", "type_constraints":
			continue
		}
		// Skip the equal sign (non-named node) and take the first expression child node
		switch child.Type() {
		case "string_literal":
			return child.Content(src), true
		case "integer_literal":
			return child.Content(src), true
		case "real_literal":
			return child.Content(src), true
		case "boolean_literal":
			return child.Content(src), true
		case "character_literal":
			return child.Content(src), true
		}
	}
	return "", false
}
