package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	argumentConcatenatedString = "concatenated_string"
	argumentFloat              = "float"
)

// pyLiteralArguments flattens only explicit positional tuple/list expansions in evaluation order.
func pyLiteralArguments(call *sitter.Node) ([]*sitter.Node, bool) {
	return pipeline.PositionalCallArguments(call, (&PyHandler{}).SourceBindingSyntax())
}

// pyLiteralArgumentType publishes literal identities only; annotations and names are not runtime proofs.
func pyLiteralArgumentType(node *sitter.Node, src []byte) string {
	for node != nil && node.Type() == operationSyntaxParenthesizedValue {
		node = node.NamedChild(0)
	}
	if node == nil {
		return ""
	}
	switch node.Type() {
	case operationMappingString:
		text := strings.ToLower(node.Content(src))
		quote := strings.IndexAny(text, "\"'")
		if quote < 0 {
			return ""
		}
		if strings.Contains(text[:quote], "b") {
			return "builtins.bytes"
		}
		return "builtins.str"
	case argumentConcatenatedString:
		var result string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			value := pyLiteralArgumentType(node.NamedChild(i), src)
			if value == "" || result != "" && result != value {
				return ""
			}
			result = value
		}
		return result
	case sourceAccessInteger:
		return "builtins.int"
	case argumentFloat:
		return "builtins.float"
	}
	return ""
}

// pyArgumentMetadata preserves unknown argument lists and exact positional literal types.
func pyArgumentMetadata(meta map[string]any, call *sitter.Node, src []byte) map[string]any {
	args, ok := pyLiteralArguments(call)
	if !ok || len(args) == 0 {
		return meta
	}
	types := make([]string, len(args))
	for i, arg := range args {
		types[i] = pyLiteralArgumentType(arg, src)
	}
	if meta == nil {
		meta = make(map[string]any)
	}
	meta[basetypes.MetaArgTypes] = types
	return meta
}
