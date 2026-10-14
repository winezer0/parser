package functions

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// FunctionBody stores one syntax declaration and its body node.
type FunctionBody struct {
	Declaration *sitter.Node
	Body        *sitter.Node
	StartLine   int
}

// FunctionBodyIndex maps emitted function IDs to syntax declarations in AST order.
type FunctionBodyIndex struct {
	ByID  map[string]FunctionBody
	Order []string
}

// FindEnclosingFuncAtByte returns the smallest indexed declaration containing the source offset.
func (index *FunctionBodyIndex) FindEnclosingFuncAtByte(offset uint32) string {
	if index == nil {
		return ""
	}
	ownerID := ""
	ownerWidth := ^uint32(0)
	for _, candidateID := range index.Order {
		entry := index.ByID[candidateID]
		declaration := entry.Declaration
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

// BuildFunctionBodyIndex builds a function body index with one preorder AST traversal.
func BuildFunctionBodyIndex(root *sitter.Node, ranges *basetypes.FuncRangeIndex, declarationTypes ...string) *FunctionBodyIndex {
	return BuildFunctionBodyIndexWithResolver(root, ranges, func(node *sitter.Node) *sitter.Node {
		return node.ChildByFieldName("body")
	}, declarationTypes...)
}

// BuildFunctionBodyIndexWithResolver builds an index using a grammar-specific body resolver.
func BuildFunctionBodyIndexWithResolver(root *sitter.Node, ranges *basetypes.FuncRangeIndex, bodyResolver func(*sitter.Node) *sitter.Node, declarationTypes ...string) *FunctionBodyIndex {
	index := &FunctionBodyIndex{ByID: make(map[string]FunctionBody)}
	if root == nil || ranges == nil || bodyResolver == nil || len(declarationTypes) == 0 {
		return index
	}
	types := make(map[string]bool, len(declarationTypes))
	for _, declarationType := range declarationTypes {
		types[declarationType] = true
	}
	rangeOccurrences := make(map[[2]int]int)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if types[node.Type()] {
			startLine := int(node.StartPoint().Row) + 1
			endLine := int(node.EndPoint().Row) + 1
			rangeKey := [2]int{startLine, endLine}
			occurrence := rangeOccurrences[rangeKey]
			rangeOccurrences[rangeKey] = occurrence + 1
			ownerID := ranges.FindByRangeAt(startLine, endLine, occurrence)
			if ownerID == "" {
				ownerID = ranges.FindEnclosingFunc(startLine)
			}
			if ownerID != "" {
				if _, exists := index.ByID[ownerID]; !exists {
					if body := bodyResolver(node); body != nil {
						index.ByID[ownerID] = FunctionBody{Declaration: node, Body: body, StartLine: startLine}
						index.Order = append(index.Order, ownerID)
					}
				}
			}
		}
		for childIndex := 0; childIndex < int(node.NamedChildCount()); childIndex++ {
			walk(node.NamedChild(childIndex))
		}
	}
	walk(root)
	return index
}
