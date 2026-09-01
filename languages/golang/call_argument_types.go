package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// stampGoArgumentTypes records only syntax- or environment-proven type hints.
// Unknown arguments remain empty and never reject a candidate by themselves.
func stampGoArgumentTypes(edge *basetypes.Edge, call goDeferredCall, tenv typeEnv, src []byte) {
	if edge == nil || call.callNode == nil {
		return
	}
	arguments := call.callNode.ChildByFieldName("arguments")
	if arguments == nil || arguments.NamedChildCount() == 0 {
		return
	}
	types := make([]string, 0, arguments.NamedChildCount())
	for i := 0; i < int(arguments.NamedChildCount()); i++ {
		types = append(types, goArgumentTypeHint(arguments.NamedChild(i), tenv, src))
	}
	meta := edge.Meta
	if meta == nil {
		meta = make(map[string]any)
		edge.Meta = meta
	}
	meta[basetypes.MetaArgTypes] = types
}

func goArgumentTypeHint(node *sitter.Node, tenv typeEnv, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	if node.Type() == "identifier" {
		if declared, ok := tenv[text]; ok {
			return normalizeGoTypeHint(declared)
		}
	}
	if unwrapped := strings.TrimSpace(strings.Trim(text, "()")); unwrapped != text {
		if declared, ok := tenv[unwrapped]; ok {
			return normalizeGoTypeHint(declared)
		}
	}
	switch node.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		return "string"
	case "int_literal":
		return "int"
	case "float_literal":
		return "float64"
	case "rune_literal":
		return "rune"
	case "true", "false":
		return "bool"
	case "nil":
		return "nil"
	case "parenthesized_expression":
		return goArgumentTypeHint(node.NamedChild(0), tenv, src)
	case "unary_expression":
		operand := node.NamedChild(0)
		if operand == nil {
			return ""
		}
		operandType := goArgumentTypeHint(operand, tenv, src)
		if strings.HasPrefix(text, "&") && operandType != "" && operandType != "nil" {
			return "*" + strings.TrimPrefix(operandType, "*")
		}
		return operandType
	case "composite_literal", "type_conversion_expression":
		typeNode := node.ChildByFieldName("type")
		if typeNode != nil {
			return normalizeGoTypeHint(typeNode.Content(src))
		}
	case "call_expression":
		return normalizeGoTypeHint(inferTypeFromGoExpr(node, src))
	}
	return ""
}

// normalizeGoTypeHint removes syntax noise while preserving pointer and qualified type information.
func normalizeGoTypeHint(value string) string {
	typeName := strings.TrimSpace(value)
	typeName = strings.TrimPrefix(typeName, "(")
	typeName = strings.TrimSuffix(typeName, ")")
	return strings.TrimSpace(typeName)
}
