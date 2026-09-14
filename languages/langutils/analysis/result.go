package analysis

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type sourceRange struct{ startLine, endLine int }

// StampResult calculates metrics for callable nodes that match AST declarations.
func StampResult(root *sitter.Node, result *basetypes.ExtractionResult, language string) {
	if root == nil || result == nil {
		return
	}
	if _, ok := languageSpecs[language]; !ok {
		return
	}
	indexed := make(map[sourceRange][]*basetypes.Node)
	for _, node := range result.Nodes {
		if node == nil || !isCallable(node.Kind) {
			continue
		}
		key := sourceRange{node.StartLine, node.EndLine}
		indexed[key] = append(indexed[key], node)
	}
	stampDeclarations(root, language, indexed)
}

func isCallable(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindFunction || kind == basetypes.KindMethod || kind == basetypes.KindClosure
}

func stampDeclarations(node *sitter.Node, language string, indexed map[sourceRange][]*basetypes.Node) {
	if node == nil {
		return
	}
	if !declarationTypes[language][node.Type()] {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			stampDeclarations(node.NamedChild(i), language, indexed)
		}
		return
	}
	body := declarationBody(node, language)
	if body != nil {
		key := sourceRange{int(node.StartPoint().Row) + 1, int(node.EndPoint().Row) + 1}
		if metrics, ok := Analyze(body, language); ok {
			for _, callable := range indexed[key] {
				Apply(callable, metrics)
			}
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		stampDeclarations(node.NamedChild(i), language, indexed)
	}
}

func declarationBody(node *sitter.Node, language string) *sitter.Node {
	if body := node.ChildByFieldName("body"); body != nil {
		return body
	}
	if language != basetypes.LanguageKotlin || node.Type() != "function_declaration" {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "function_body" {
			return child
		}
	}
	return nil
}
