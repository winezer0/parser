package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// stampGoArgumentTypes records only syntax- or environment-proven type hints.
// Unknown arguments remain empty and never reject a candidate by themselves.
func stampGoArgumentTypes(spec *tsemitter.EdgeSpec, call goDeferredCall, tenv typeEnv, src []byte, index basetypes.LexicalQuery) {
	if spec == nil || call.callNode == nil {
		return
	}
	arguments := call.callNode.ChildByFieldName("arguments")
	if arguments == nil || arguments.NamedChildCount() == 0 {
		return
	}
	types := make([]string, 0, arguments.NamedChildCount())
	for i := 0; i < int(arguments.NamedChildCount()); i++ {
		argument := arguments.NamedChild(i)
		if argument.Inner().IsExtra() {
			continue
		}
		if argument.Type() == operationSyntaxVariadicArgument && argument.NamedChildCount() == 1 {
			ensureGoEdgeSpecMeta(spec)[basetypes.MetaCallVariadicExpanded] = true
			argument = argument.NamedChild(0)
		}
		types = append(types, goArgumentTypeHint(argument, tenv, src, index))
	}
	ensureGoEdgeSpecMeta(spec)[basetypes.MetaArgTypes] = types
}

// goArgumentTypeHint preserves visible declarations and exact pointer operations.
func goArgumentTypeHint(node *sitter.Node, tenv typeEnv, src []byte, index basetypes.LexicalQuery) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	if node.Type() == "identifier" {
		if declared, found := goVisibleArgumentDeclaration(node, src, index); found {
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
		return goArgumentTypeHint(node.NamedChild(0), tenv, src, index)
	case "unary_expression":
		operand := node.NamedChild(0)
		if operand == nil {
			return ""
		}
		operandType := goArgumentTypeHint(operand, tenv, src, index)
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
func goVisibleArgumentDeclaration(use *sitter.Node, src []byte, index basetypes.LexicalQuery) (string, bool) {
	if index == nil {
		return "", false
	}
	result := index.Lookup(use.Content(src), basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(use.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(use.StartPoint().Column)})
	if result.State == basetypes.LexicalAbsent || result.Binding.Kind == basetypes.LexicalImport {
		return "", false
	}
	if result.State != basetypes.LexicalBound {
		return "", true
	}
	if result.Binding.TypeName != "" {
		return normalizeGoTypeHint(strings.Replace(result.Binding.TypeName, "...", "[]", 1)), true
	}
	root := use
	for root.Parent() != nil {
		root = root.Parent()
	}
	name := use.Content(src)
	var chosen *sitter.Node
	walkAST(root, func(node *sitter.Node) bool {
		if node.Type() == "identifier" && basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row) == result.Binding.Declaration.Line && basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column) == result.Binding.Declaration.Column {
			chosen = node
			return false
		}
		return true
	})
	for chosen != nil && chosen.Type() != "short_var_declaration" && chosen.Type() != "var_spec" && chosen.Type() != "const_spec" {
		chosen = chosen.Parent()
	}
	if chosen != nil && chosen.Type() == "short_var_declaration" {
		if rhs := goAssignRHSExpr(chosen, name, src); rhs != nil {
			return goArgumentTypeHint(rhs, nil, src, index), true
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
