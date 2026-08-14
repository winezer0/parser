package java

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type javaFunctionBody struct {
	declaration *sitter.Node
	body        *sitter.Node
}

type javaFunctionBodyIndex map[string]javaFunctionBody

// buildJavaFunctionBodyIndex maps emitted function IDs to their declarations and bodies with one AST traversal.
func buildJavaFunctionBodyIndex(root *sitter.Node, ranges *funcRange) javaFunctionBodyIndex {
	index := make(javaFunctionBodyIndex)
	if root == nil || ranges == nil {
		return index
	}
	walkJavaNodes(root, func(node *sitter.Node) bool {
		if !isJavaFunctionDeclaration(node) {
			return true
		}
		ownerID := ranges.FindEnclosingFunc(int(node.StartPoint().Row) + 1)
		if ownerID == "" {
			return false
		}
		body := node.ChildByFieldName("body")
		if body != nil {
			if _, exists := index[ownerID]; !exists {
				index[ownerID] = javaFunctionBody{declaration: node, body: body}
			}
		}
		return false
	})
	return index
}

// isJavaFunctionDeclaration reports Java method and constructor declarations.
func isJavaFunctionDeclaration(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	return node.Type() == "method_declaration" || node.Type() == "constructor_declaration"
}

// buildJavaFunctionBodyIndexFromResult returns the cached language index when available.
func buildJavaFunctionBodyIndexFromResult(root *sitter.Node, result *basetypes.ExtractionResult) javaFunctionBodyIndex {
	if result == nil {
		return make(javaFunctionBodyIndex)
	}
	return buildJavaFunctionBodyIndex(root, basetypes.BuildFuncRangeIndex(result))
}
