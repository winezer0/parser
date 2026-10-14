package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type csharpFunctionBody struct {
	declaration *sitter.Node
	body        *sitter.Node
	startLine   int
}

type csharpFunctionBodyIndex map[string]csharpFunctionBody

type csharpParameterTypeIndex map[string]map[string]string

// csharpOwnerIDAtByte resolves the innermost indexed declaration containing a source offset.
func csharpOwnerIDAtByte(offset uint32, index csharpFunctionBodyIndex) string {
	ownerID := ""
	ownerWidth := ^uint32(0)
	for candidateID, entry := range index {
		declaration := entry.declaration
		if declaration == nil || offset < declaration.StartByte() || offset >= declaration.EndByte() {
			continue
		}
		width := declaration.EndByte() - declaration.StartByte()
		if width < ownerWidth {
			ownerID, ownerWidth = candidateID, width
		}
	}
	return ownerID
}

// csharpOwnerIDAt resolves one AST occurrence to its exact method or constructor.
func csharpOwnerIDAt(node *sitter.Node, index csharpFunctionBodyIndex, ranges *funcRange) string {
	for current := node; current != nil; current = current.Parent() {
		if !isCSharpFunctionDeclaration(current) {
			continue
		}
		for ownerID, entry := range index {
			if entry.declaration != nil && entry.declaration.Equal(current) {
				return ownerID
			}
		}
		return ""
	}
	if node != nil {
		return findEnclosingFunc(ranges, int(node.StartPoint().Row)+1)
	}
	return ""
}

// buildCSharpFunctionBodyIndex maps C# function IDs to declarations and bodies with one AST traversal.
func buildCSharpFunctionBodyIndex(root *sitter.Node, ranges *funcRange, result *basetypes.ExtractionResult, src []byte) csharpFunctionBodyIndex {
	index := make(csharpFunctionBodyIndex)
	if root == nil || ranges == nil {
		return index
	}
	byName := csharpMethodNodes(result)
	used := make(map[string]int)
	walkCSharpNodes(root, func(node *sitter.Node) bool {
		if isCSharpNestedCallable(node) {
			return false
		}
		if !isCSharpFunctionDeclaration(node) {
			return true
		}
		startLine := int(node.StartPoint().Row) + 1
		ownerID := csharpMethodOwner(node, byName, used, src)
		if ownerID == "" {
			ownerID = ranges.FindEnclosingFunc(startLine)
		}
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

func csharpMethodNodes(result *basetypes.ExtractionResult) map[string][]*basetypes.Node {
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

func csharpMethodOwner(node *sitter.Node, byName map[string][]*basetypes.Node, used map[string]int, src []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := strings.TrimSpace(nameNode.Content(src))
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

// isCSharpFunctionDeclaration reports method and constructor declarations.
func isCSharpFunctionDeclaration(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	return node.Type() == "method_declaration" || node.Type() == "constructor_declaration" || isCSharpNestedCallable(node)
}

// isCSharpNestedCallable reports a callable body without a method node identity.
func isCSharpNestedCallable(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	return node.Type() == "local_function_statement" || node.Type() == "lambda_expression"
}

// buildCSharpParameterTypeIndex maps each callable's parameter names to declared types.
func buildCSharpParameterTypeIndex(functions csharpFunctionBodyIndex, src []byte, aliases csharpAliasMap) csharpParameterTypeIndex {
	index := make(csharpParameterTypeIndex)
	for ownerID, entry := range functions {
		params := entry.declaration.ChildByFieldName("parameters")
		if params == nil {
			continue
		}
		for _, param := range csharpParameterNodes(entry.declaration) {
			nameNode := param.ChildByFieldName("name")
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
