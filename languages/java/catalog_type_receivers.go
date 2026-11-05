package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
	sitter "github.com/winezer0/parser/tsitter"
)

type javaCatalogReceiver struct{ typeName, packagePath string }

// javaQualifiedCatalogReceiver preserves an explicit qualified declaration without guessing imports.
func javaQualifiedCatalogReceiver(call *sitter.Node, name string, context javaCallReceiverContext) javaCatalogReceiver {
	value := javaLexicalLookup(context.result, call, name, basetypes.LexicalNamespaceValue)
	if value.State != basetypes.LexicalBound || value.Binding.Kind == basetypes.LexicalImport || value.Dynamic || value.Deferred {
		return javaCatalogReceiver{}
	}
	typeName := strings.TrimSpace(value.Binding.TypeName)
	separator := strings.LastIndex(typeName, ".")
	if separator <= 0 || separator == len(typeName)-1 {
		return javaCatalogReceiver{}
	}
	root := strings.SplitN(typeName, ".", 2)[0]
	if javaLexicalLookup(context.result, call, root, basetypes.LexicalNamespaceType).State != basetypes.LexicalAbsent || javaLexicalLookup(context.result, call, root, basetypes.LexicalNamespaceValue).State != basetypes.LexicalAbsent {
		return javaCatalogReceiver{}
	}
	return javaNestedCatalogType(typeName[:separator], []string{typeName[separator+1:]})
}

// javaNestedCatalogReceiver selects only declared nested types below an actual imported type.
func javaNestedCatalogReceiver(call *sitter.Node, context javaCallReceiverContext) javaCatalogReceiver {
	if call == nil || context.result == nil {
		return javaCatalogReceiver{}
	}
	parts := javaTypeSelectorParts(call.ChildByFieldName(sourceAccessObject), context.src)
	if len(parts) < 2 {
		return javaCatalogReceiver{}
	}
	root := parts[0]
	value := javaLexicalLookup(context.result, call, root, basetypes.LexicalNamespaceValue)
	typed := javaLexicalLookup(context.result, call, root, basetypes.LexicalNamespaceType)
	if value.State != basetypes.LexicalAbsent || typed.State != basetypes.LexicalBound || typed.Binding.Kind != basetypes.LexicalImport || typed.Dynamic || typed.Deferred {
		return javaCatalogReceiver{}
	}
	var result javaCatalogReceiver
	for _, binding := range context.result.ImportBindingFacts {
		if binding.LocalName != root || binding.BindingKind != basetypes.ImportBindingKindNamed || binding.StartLine <= 0 || binding.StartLine >= basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row) {
			continue
		}
		candidate := javaNestedCatalogType(strings.ReplaceAll(binding.ImportPath, "/", "."), parts[1:])
		if candidate.typeName == "" || result.typeName != "" && result != candidate {
			return javaCatalogReceiver{}
		}
		result = candidate
	}
	return result
}

// javaNestedCatalogType requires every selected component to be a catalog-declared type, not a field.
func javaNestedCatalogType(parent string, parts []string) javaCatalogReceiver {
	var result javaCatalogReceiver
	for _, name := range parts {
		_, standard := stdlib.LookupType(basetypes.LanguageJava, parent, name)
		_, external := externalapi.LookupType(basetypes.LanguageJava, parent, name)
		if !standard && !external {
			return javaCatalogReceiver{}
		}
		result = javaCatalogReceiver{typeName: name, packagePath: parent}
		parent += "." + name
	}
	return result
}

// javaTypeSelectorParts accepts only an identifier followed by actual static selector syntax.
func javaTypeSelectorParts(object *sitter.Node, source []byte) []string {
	var reversed []string
	for object != nil && object.Type() == operationSyntaxFieldAccess {
		field := object.ChildByFieldName(sourceAccessField)
		if field == nil || field.Type() != sourceAccessIdentifier {
			return nil
		}
		reversed = append(reversed, field.Content(source))
		object = object.ChildByFieldName(sourceAccessObject)
	}
	if object == nil || object.Type() != sourceAccessIdentifier {
		return nil
	}
	parts := []string{object.Content(source)}
	for index := len(reversed) - 1; index >= 0; index-- {
		parts = append(parts, reversed[index])
	}
	return parts
}
