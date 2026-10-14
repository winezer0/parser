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

// javaOwnerIDAtByte resolves the innermost indexed method containing a source offset.
func javaOwnerIDAtByte(offset uint32, index javaFunctionBodyIndex) string {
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

// buildJavaFunctionBodyIndex maps every emitted method body, including nested methods.
func buildJavaFunctionBodyIndex(root *sitter.Node, result *basetypes.ExtractionResult) javaFunctionBodyIndex {
	index := make(javaFunctionBodyIndex)
	if root == nil || result == nil {
		return index
	}
	owners := javaMethodASTOwners(root, result)
	walkJavaNodes(root, func(node *sitter.Node) bool {
		if !isJavaFunctionDeclaration(node) {
			return true
		}
		ownerID := owners[node.Id()]
		if ownerID == "" {
			return true
		}
		body := node.ChildByFieldName("body")
		if body != nil {
			index[ownerID] = javaFunctionBody{declaration: node, body: body}
		}
		return true
	})
	return index
}

// javaMethodASTOwners matches methods by exact declaration site, not line or name order.
func javaMethodASTOwners(root *sitter.Node, result *basetypes.ExtractionResult) map[uintptr]string {
	owners := make(map[uintptr]string)
	if root == nil || result == nil {
		return owners
	}
	bySite := make(map[[2]int]string)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindMethod {
			bySite[[2]int{node.StartLine, node.StartCol}] = node.ID
		}
	}
	walkJavaNodes(root, func(node *sitter.Node) bool {
		if isJavaFunctionDeclaration(node) {
			site := [2]int{int(node.StartPoint().Row) + 1, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
			if ownerID := bySite[site]; ownerID != "" {
				owners[node.Id()] = ownerID
			}
		}
		return true
	})
	return owners
}

// isJavaFunctionDeclaration reports Java method and constructor declarations.
func isJavaFunctionDeclaration(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	return node.Type() == "method_declaration" || node.Type() == "constructor_declaration"
}
