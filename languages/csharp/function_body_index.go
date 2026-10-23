package csharp

import (
	"github.com/winezer0/parser/languages/csharp/syntax"
	"sort"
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

// csharpBodyOwners gives methods and nested callables a stable processing order.
func csharpBodyOwners(bodies csharpFunctionBodyIndex) []string {
	owners := make([]string, 0, len(bodies))
	for owner := range bodies {
		owners = append(owners, owner)
	}
	sort.Slice(owners, func(i, j int) bool {
		left, right := bodies[owners[i]].declaration, bodies[owners[j]].declaration
		if left.StartByte() != right.StartByte() {
			return left.StartByte() < right.StartByte()
		}
		return owners[i] < owners[j]
	})
	return owners
}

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
	syntax.Walk(root, func(node *sitter.Node) bool {
		if isCSharpNestedCallable(node) {
			return false
		}
		if !isCSharpFunctionDeclaration(node) {
			return true
		}
		startLine := int(node.StartPoint().Row) + 1
		ownerID := csharpMethodOwner(node, byName, src)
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

func csharpMethodOwner(node *sitter.Node, byName map[string][]*basetypes.Node, src []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	name := strings.TrimSpace(nameNode.Content(src))
	if name == "" {
		return ""
	}
	candidates := byName[name]
	meta := make(map[string]any)
	stampCSharpDeclaration(meta, nameNode)
	for _, candidate := range candidates {
		if identity := candidate.Meta[basetypes.MetaLexicalDeclaration]; identity != nil {
			if identity == meta[basetypes.MetaLexicalDeclaration] {
				return candidate.ID
			}
		}
	}
	return ""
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
	return node.Type() == "local_function_statement" || node.Type() == "lambda_expression" || node.Type() == "anonymous_method_expression"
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
