package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsitter"
)

// cBuildFunctionBodies associates syntax with its exact emitted declaration token.
func cBuildFunctionBodies(root *tsitter.Node, result *basetypes.ExtractionResult) *functions.FunctionBodyIndex {
	index := &functions.FunctionBodyIndex{ByID: map[string]functions.FunctionBody{}}
	if root == nil || result == nil {
		return index
	}
	byToken := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction || node.Meta[basetypes.MetaPrototype] == true {
			continue
		}
		key, _ := node.Meta[basetypes.MetaLexicalDeclaration].(string)
		if key != "" {
			byToken[key] = node.ID
		}
	}
	var walk func(*tsitter.Node)
	walk = func(node *tsitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "function_definition" {
			key := cDeclarationKey(cDeclaratorIdentifier(node.ChildByFieldName("declarator")))
			if id := byToken[key]; id != "" {
				index.Order = append(index.Order, id)
				index.ByID[id] = functions.FunctionBody{Declaration: node, Body: cFindFunctionBody(node), StartLine: cPosition(node).Line}
			}
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
	return index
}
