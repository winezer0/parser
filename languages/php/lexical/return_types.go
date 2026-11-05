package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	phpFunctionCallExpression = "function_call_expression"
	phpFunctionField          = "function"
	phpReturnTypeField        = "return_type"
	phpNamespaceSeparator     = "\\"
	phpCompositeTypeTokens    = "|&?$"
)

// declaredReturnType retains only an explicit single named return type at its declaration scope.
func (b *builder) declaredReturnType(node *tsitter.Node, scope int) string {
	typeNode := node.ChildByFieldName(phpReturnTypeField)
	raw := strings.TrimSpace(b.text(typeNode))
	if raw == "" || strings.ContainsAny(raw, phpCompositeTypeTokens) {
		return ""
	}
	if strings.HasPrefix(raw, phpNamespaceSeparator) {
		return strings.ToLower(strings.TrimPrefix(raw, phpNamespaceSeparator))
	}
	parts := strings.Split(raw, phpNamespaceSeparator)
	selected := b.lookup(strings.ToLower(parts[0]), basetypes.LexicalNamespaceType, typeNode)
	if selected.State == basetypes.LexicalBound {
		parts[0] = selected.Binding.TypeName
		return strings.ToLower(strings.Join(parts, phpNamespaceSeparator))
	}
	if selected.State != basetypes.LexicalAbsent {
		return ""
	}
	return strings.ToLower(strings.Trim(b.namespaces[scope]+phpNamespaceSeparator+raw, phpNamespaceSeparator))
}
