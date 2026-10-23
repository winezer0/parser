package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppDeclarationTypeName gets the type name from a declaration
func cppDeclarationTypeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		typeName := cppNormalizeTypeName(typeNode.Content(src))
		if typeName == "auto" {
			return ""
		}
		return typeName
	}
	return ""
}

// cppNormalizeTypeName normalizes C++ type names  C++
func cppNormalizeTypeName(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	for _, prefix := range []string{"const ", "struct ", "class ", "typename ", "volatile "} {
		typeName = strings.TrimPrefix(typeName, prefix)
	}
	typeName = strings.TrimSpace(strings.TrimRight(typeName, "*& "))
	if index := strings.Index(typeName, "<"); index >= 0 {
		typeName = strings.TrimSpace(typeName[:index])
	}
	return typeName
}

// buildCppTypeIndex builds a type name index, including using namespace expansion , using namespace
func (h *CppHandler) buildCppTypeIndex(result *basetypes.ExtractionResult) map[string]bool {
	index := make(map[string]bool)
	if result != nil && result.FileFactIndex != nil {
		for _, name := range result.FileFactIndex.TypeNames() {
			index[name] = true
			if i := strings.LastIndex(name, "::"); i > 0 {
				index[name[i+2:]] = true
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindType && node.Name != "" {
			index[node.Name] = true
			// If the type name contains ::, extract the last segment as an unqualified name ::,
			if i := strings.LastIndex(node.Name, "::"); i > 0 {
				shortName := node.Name[i+2:]
				index[shortName] = true
			}
		}
	}
	return index
}
