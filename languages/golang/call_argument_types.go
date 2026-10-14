package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// stampGoArgumentTypes records only syntax- or environment-proven type hints.
// Unknown arguments remain empty and never reject a candidate by themselves.
func stampGoArgumentTypes(spec *tsemitter.EdgeSpec, call goDeferredCall, tenv typeEnv, src []byte) {
	if spec == nil || call.callNode == nil {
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
	ensureGoEdgeSpecMeta(spec)[basetypes.MetaArgTypes] = types
}

// goArgumentTypeHint preserves visible declarations and exact pointer operations.
func goArgumentTypeHint(node *sitter.Node, tenv typeEnv, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	if node.Type() == "identifier" {
		if declared, found := goVisibleArgumentDeclaration(node, src); found {
			return declared
		}
		if declared, ok := tenv[text]; ok {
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
			return "*" + operandType
		}
		if strings.HasPrefix(text, "*") {
			if strings.HasPrefix(operandType, "*") {
				return strings.TrimPrefix(operandType, "*")
			}
			return ""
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

// goVisibleArgumentDeclaration resolves raw types within the nearest callable and visible block.
// A declaration without type evidence masks outer bindings and file-wide hints.
func goVisibleArgumentDeclaration(use *sitter.Node, src []byte) (string, bool) {
	root := use
	for root.Parent() != nil {
		root = root.Parent()
		if root.Type() == "function_declaration" || root.Type() == "method_declaration" || root.Type() == "func_literal" {
			break
		}
	}
	name := use.Content(src)
	var chosen *sitter.Node
	var scopeStart uint32
	walkAST(root, func(node *sitter.Node) bool {
		if node.StartByte() >= use.StartByte() {
			return false
		}
		if !goDeclarationBindsName(node, src, name) || !goBindingVisibleAt(node, use) {
			return true
		}
		scope := enclosingGoBindingScope(node)
		if !goNodeContains(scope, use) {
			return true
		}
		if chosen == nil || scope.StartByte() >= scopeStart {
			chosen, scopeStart = node, scope.StartByte()
		}
		return true
	})
	if chosen == nil {
		return "", false
	}
	if typ := chosen.ChildByFieldName("type"); typ != nil {
		value := normalizeGoTypeHint(typ.Content(src))
		if chosen.Type() == "variadic_parameter_declaration" {
			value = "[]" + value
		}
		return value, true
	}
	if chosen.Type() == "short_var_declaration" {
		if rhs := goAssignRHSExpr(chosen, name, src); rhs != nil {
			return goArgumentTypeHint(rhs, nil, src), true
		}
	}
	return "", true
}

// normalizeGoTypeHint removes syntax noise while preserving pointer and qualified type information.
func normalizeGoTypeHint(value string) string {
	typeName := strings.TrimSpace(value)
	typeName = strings.TrimPrefix(typeName, "(")
	typeName = strings.TrimSuffix(typeName, ")")
	return strings.TrimSpace(typeName)
}
