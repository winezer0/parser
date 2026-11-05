package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/externalapi"
	sitter "github.com/winezer0/parser/tsitter"
)

// kotlinCatalogConstruction selects only actual imported catalog types and declared constructors.
func kotlinCatalogConstruction(node *sitter.Node, source []byte, result *basetypes.ExtractionResult) (basetypes.ToNode, bool) {
	if node == nil || result == nil || node.NamedChildCount() == 0 {
		return basetypes.ToNode{}, false
	}
	fn := node.NamedChild(0)
	root, nested := fn.Content(source), ""
	if fn.Type() == "navigation_expression" {
		receiver := kotlinNavigationReceiver(fn)
		if receiver == nil || receiver.Type() != "simple_identifier" {
			return basetypes.ToNode{}, false
		}
		root, nested = receiver.Content(source), kotlinNavigationFieldName(fn, source)
	}
	if result.LexicalIndex == nil {
		return basetypes.ToNode{}, false
	}
	at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
	selectedImport := result.LexicalIndex.Lookup(root, at)
	if selectedImport.State != basetypes.LexicalBound || selectedImport.Binding.Kind != basetypes.LexicalImport || !selectedImport.Binding.Stable || selectedImport.Dynamic {
		return basetypes.ToNode{}, false
	}
	for _, declared := range result.Nodes {
		if declared.Name == root && declared.Kind == basetypes.KindType {
			return basetypes.ToNode{}, false
		}
	}
	var selected basetypes.ToNode
	for _, binding := range result.ImportBindingFacts {
		if binding.LocalName != root || binding.BindingKind != basetypes.ImportBindingKindNamed || binding.StartLine <= 0 || binding.StartLine >= basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row) {
			continue
		}
		if binding.StartLine != selectedImport.Binding.Declaration.Line || binding.StartCol != selectedImport.Binding.Declaration.Column {
			continue
		}
		pkg, name := strings.ReplaceAll(binding.ImportPath, "/", "."), binding.ImportedName
		if _, ok := externalapi.LookupType(basetypes.LanguageKotlin, pkg, name); !ok {
			continue
		}
		if nested != "" {
			pkg, name = pkg+"."+name, nested
		}
		if _, ok := externalapi.LookupType(basetypes.LanguageKotlin, pkg, name); !ok {
			continue
		}
		if _, ok := externalapi.LookupReceiverMethod(basetypes.LanguageKotlin, pkg, name, name); !ok {
			continue
		}
		candidate := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: name, Method: name, TypeName: name, PkgName: pkg, Language: basetypes.LanguageKotlin, ArgCount: kotlinCallArity(node)}
		if selected.Name != "" && selected.ToNodeID() != candidate.ToNodeID() {
			return basetypes.ToNode{}, false
		}
		selected = candidate
	}
	return selected, selected.Name != ""
}
