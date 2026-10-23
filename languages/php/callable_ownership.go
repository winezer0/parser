package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsitter"
)

// phpCanonicalClosureBodies retains exact syntax ownership after P0 identity enrichment.
func phpCanonicalClosureBodies(previous map[string]*tsitter.Node, result *basetypes.ExtractionResult) map[string]*tsitter.Node {
	byPosition := map[basetypes.LexicalPosition]*tsitter.Node{}
	for _, syntax := range previous {
		byPosition[phpPosition(syntax)] = syntax
	}
	current := map[string]*tsitter.Node{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure {
			continue
		}
		if syntax := byPosition[basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}]; syntax != nil {
			current[node.ID] = syntax
		}
	}
	return current
}

// phpExactFunctionBodies joins callable syntax and graph declarations by their exact starting spans.
func phpExactFunctionBodies(root *tsitter.Node, result *basetypes.ExtractionResult) *functions.FunctionBodyIndex {
	index := &functions.FunctionBodyIndex{ByID: map[string]functions.FunctionBody{}}
	if root == nil || result == nil {
		return index
	}
	owners := map[basetypes.LexicalPosition]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod {
			owners[basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}] = node.ID
		}
	}
	walkPhpNodes(root, func(node *tsitter.Node) bool {
		if node.Type() != "function_definition" && node.Type() != "method_declaration" {
			return true
		}
		owner := owners[phpPosition(node)]
		body := node.ChildByFieldName("body")
		if owner != "" && body != nil {
			index.ByID[owner] = functions.FunctionBody{Declaration: node, Body: body, StartLine: phpPosition(node).Line}
			index.Order = append(index.Order, owner)
		}
		return true
	})
	return index
}
