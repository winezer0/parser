package lexical

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

const (
	phpCallableStringSyntax    = "string"
	phpCallableEncapsedSyntax  = "encapsed_string"
	phpCallableVariableSyntax  = "variable_name"
	phpCallableAnonymousSyntax = "anonymous_function"
	phpCallableArrowSyntax     = "arrow_function"
)

// CallableStringLiteral accepts a complete PHP string token without interpolation.
func CallableStringLiteral(node *tsitter.Node, source []byte) string {
	if node == nil || (node.Type() != phpCallableStringSyntax && node.Type() != phpCallableEncapsedSyntax) {
		return ""
	}
	return decodeCallableString(node.Content(source))
}

// decodeCallableString applies PHP quoting rules only to an admitted string token.
func decodeCallableString(value string) string {
	if len(value) < 2 {
		return ""
	}
	if value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.NewReplacer(`\\`, `\`, `\'`, `'`).Replace(value[1 : len(value)-1])
	}
	if value[0] != '"' || value[len(value)-1] != '"' || strings.Contains(value, "$") {
		return ""
	}
	decoded, err := strconv.Unquote(value)
	if err != nil {
		return ""
	}
	return decoded
}

// callableInitializer records exact same-file callable identity from a stable value initializer.
func (b *builder) callableInitializer(value *tsitter.Node) *basetypes.LexicalPosition {
	if value == nil {
		return nil
	}
	if value.Type() == phpCallableAnonymousSyntax || value.Type() == phpCallableArrowSyntax {
		at := position(value, false)
		return &at
	}
	if value.Type() == phpCallableVariableSyntax {
		selected := b.lookup(b.text(value), "", value)
		if selected.State == basetypes.LexicalBound && selected.Binding.Stable && !selected.Dynamic && !selected.Deferred {
			return selected.Binding.CallableDeclaration
		}
		return nil
	}
	name := strings.ToLower(strings.TrimPrefix(CallableStringLiteral(value, b.source), `\`))
	if name == "" {
		return nil
	}
	selected := b.lookup(name, basetypes.LexicalNamespaceFunction, value)
	if selected.State != basetypes.LexicalBound || selected.Dynamic || selected.Deferred || selected.Binding.Kind != basetypes.LexicalFunction || selected.Binding.TypeName != name {
		return nil
	}
	at := selected.Binding.Declaration
	return &at
}
