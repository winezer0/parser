package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppIsValueParameter recognizes ordinary and defaulted C++ parameters.
func cppIsValueParameter(node *sitter.Node) bool {
	return node != nil && (node.Type() == "parameter_declaration" || node.Type() == "optional_parameter_declaration")
}

// cppParameterIsVoid checks whether a C-style parameter list contains only void.
func cppParameterIsVoid(node *sitter.Node, src []byte) bool {
	if node == nil || node.ChildByFieldName(cppParameterDeclaratorField) != nil {
		return false
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		return typeNode.Type() == "primitive_type" && strings.TrimSpace(typeNode.Content(src)) == "void"
	}
	return false
}

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
}

// cppOwnerIDAt finds the emitted callable enclosing one AST occurrence.
func cppOwnerIDAt(node *sitter.Node, index *functions.FunctionBodyIndex) string {
	if node == nil || index == nil {
		return ""
	}
	for current := node; current != nil; current = current.Parent() {
		if current.Type() != "function_definition" {
			continue
		}
		for _, ownerID := range index.Order {
			if entry := index.ByID[ownerID]; entry.Declaration != nil && entry.Declaration.Equal(current) {
				return ownerID
			}
		}
		return ""
	}
	return ""
}

// cppFactOwnerIDAt gives lambda facts the emitted closure identity.
func cppFactOwnerIDAt(node *sitter.Node, index *functions.FunctionBodyIndex, result *basetypes.ExtractionResult) string {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() != "lambda_expression" {
			continue
		}
		line := int(current.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(current.StartPoint().Column)
		for _, candidate := range result.Nodes {
			if candidate.Kind == basetypes.KindClosure && candidate.StartLine == line && candidate.StartCol == col {
				return candidate.ID
			}
		}
		return ""
	}
	return cppOwnerIDAt(node, index)
}
