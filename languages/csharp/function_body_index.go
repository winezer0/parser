package csharp

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

type csharpFunctionBody struct {
	declaration *sitter.Node
	body        *sitter.Node
	startLine   int
}

type csharpFunctionBodyIndex map[string]csharpFunctionBody

type csharpParameterTypeIndex map[string]map[string]string

// buildCSharpFunctionBodyIndex maps C# function IDs to declarations and bodies with one AST traversal.
func buildCSharpFunctionBodyIndex(root *sitter.Node, ranges *funcRange) csharpFunctionBodyIndex {
	index := make(csharpFunctionBodyIndex)
	if root == nil || ranges == nil {
		return index
	}
	walkCSharpNodes(root, func(node *sitter.Node) bool {
		if !isCSharpFunctionDeclaration(node) {
			return true
		}
		startLine := int(node.StartPoint().Row) + 1
		ownerID := ranges.FindEnclosingFunc(startLine)
		if ownerID == "" {
			return false
		}
		body := node.ChildByFieldName("body")
		if body != nil {
			if _, exists := index[ownerID]; !exists {
				index[ownerID] = csharpFunctionBody{declaration: node, body: body, startLine: startLine}
			}
		}
		return false
	})
	return index
}

// isCSharpFunctionDeclaration reports method and constructor declarations.
func isCSharpFunctionDeclaration(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	return node.Type() == "method_declaration" || node.Type() == "constructor_declaration"
}

// buildCSharpParameterTypeIndex maps each callable's parameter names to declared types.
func buildCSharpParameterTypeIndex(functions csharpFunctionBodyIndex, src []byte, aliases csharpAliasMap) csharpParameterTypeIndex {
	index := make(csharpParameterTypeIndex)
	for ownerID, entry := range functions {
		params := entry.declaration.ChildByFieldName("parameters")
		if params == nil {
			continue
		}
		for childIndex := 0; childIndex < int(params.NamedChildCount()); childIndex++ {
			param := params.NamedChild(childIndex)
			if param == nil {
				continue
			}
			nameNode := param.ChildByFieldName("name")
			if nameNode == nil {
				nameNode = firstCSharpIdentifier(param)
			}
			if nameNode == nil {
				continue
			}
			name := strings.TrimSpace(nameNode.Content(src))
			typeName := resolveCSharpTypeReference(csParamTypeName(param, src), aliases)
			if name == "" || typeName == "" {
				continue
			}
			if index[ownerID] == nil {
				index[ownerID] = make(map[string]string)
			}
			index[ownerID][name] = typeName
		}
	}
	return index
}

// firstCSharpIdentifier returns the first identifier child of a parameter node.
func firstCSharpIdentifier(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for childIndex := 0; childIndex < int(node.NamedChildCount()); childIndex++ {
		child := node.NamedChild(childIndex)
		if child != nil && child.Type() == "identifier" {
			return child
		}
	}
	return nil
}
