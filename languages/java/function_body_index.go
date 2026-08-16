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
func buildJavaFunctionBodyIndex(root *sitter.Node, ranges *funcRange, result *basetypes.ExtractionResult, src []byte) javaFunctionBodyIndex {
	index := make(javaFunctionBodyIndex)
	if root == nil || ranges == nil {
		return index
	}
	byName := javaMethodNodes(result)
	used := make(map[string]int)
	walkJavaNodes(root, func(node *sitter.Node) bool {
		if !isJavaFunctionDeclaration(node) {
			return true
		}
		ownerID := javaMethodOwner(node, byName, used, src)
		if ownerID == "" {
			ownerID = ranges.FindEnclosingFunc(int(node.StartPoint().Row) + 1)
		}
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

func javaMethodNodes(result *basetypes.ExtractionResult) map[string][]*basetypes.Node {
	byName := make(map[string][]*basetypes.Node)
	if result == nil {
		return byName
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindMethod {
			byName[node.Name] = append(byName[node.Name], node)
		}
	}
	return byName
}

func javaMethodOwner(node *sitter.Node, byName map[string][]*basetypes.Node, used map[string]int, src []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := nameNode.Content(src)
	if name == "" {
		return ""
	}
	candidates := byName[name]
	index := used[name]
	if index >= len(candidates) {
		return ""
	}
	used[name] = index + 1
	return candidates[index].ID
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
	return buildJavaFunctionBodyIndex(root, basetypes.BuildFuncRangeIndex(result), result, nil)
}
