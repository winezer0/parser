package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/tsitter"
)

// rustCatalogCallType projects declared catalog results after lexical selection has proved the receiver.
func rustCatalogCallType(node *tsitter.Node, target basetypes.ToNode) string {
	separator := strings.LastIndex(target.TypeName, "::")
	if separator < 0 {
		return ""
	}
	pkg, receiver := target.TypeName[:separator], target.TypeName[separator+2:]
	actual := arity.CountFieldArguments(node, "arguments")
	name := target.Method
	if name == "" {
		name = target.Name
	}
	if target.NodeKind == basetypes.KindFunction {
		factory, ok := stdlib.LookupFactoryReturn(basetypes.LanguageRust, pkg, name)
		if ok && langmeta.ReturnTypeAt(factory.ReturnTypes, 0) == receiver && rustCatalogArityMatches(factory.ArgCount, actual) {
			return target.TypeName
		}
		return ""
	}
	method, ok := stdlib.LookupReceiverMethod(basetypes.LanguageRust, pkg, receiver, name)
	if !ok || langmeta.ReturnTypeAt(method.ReturnTypes, 0) == "" || !rustCatalogArityMatches(method.ArgCount, actual) {
		return ""
	}
	result := normalizeRustTypeName(langmeta.ReturnTypeAt(method.ReturnTypes, 0))
	if strings.ContainsAny(result, "<>()[]") {
		return ""
	}
	if result == receiver {
		return target.TypeName
	}
	resultPackage := pkg
	if separator := strings.LastIndex(result, "::"); separator >= 0 {
		resultPackage, result = result[:separator], result[separator+2:]
	}
	// Only named catalog types provide receiver evidence; wrappers require explicit unwrapping.
	if _, known := stdlib.LookupType(basetypes.LanguageRust, resultPackage, result); !known {
		return ""
	}
	return resultPackage + "::" + result
}

// rustCatalogArityMatches checks explicit syntax arguments without the graph's implicit self slot.
func rustCatalogArityMatches(expected, actual *basetypes.ArityRange) bool {
	return expected == nil || actual == nil || expected.Intersects(*actual)
}
