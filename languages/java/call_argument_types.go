package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaCallArgumentTypes preserves directly known expression types, including array dimensions.
func javaCallArgumentTypes(call *sitter.Node, src []byte, result *basetypes.ExtractionResult) []string {
	args := call.ChildByFieldName(operationArgumentsField)
	if args == nil {
		return nil
	}
	types := make([]string, args.NamedChildCount())
	for i := range types {
		arg := args.NamedChild(i)
		types[i] = javaExactArgumentType(arg, src, func(name string) string {
			binding := javaLexicalLookup(result, arg, name, basetypes.LexicalNamespaceValue)
			if binding.State != basetypes.LexicalBound || binding.Dynamic || binding.Binding.TypeName == "var" {
				return ""
			}
			return strings.TrimSpace(binding.Binding.TypeName)
		})
	}
	return types
}
