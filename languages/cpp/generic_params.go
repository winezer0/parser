package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppTemplateParams extracts template parameters from template_declaration and generates KindGenericParam nodes  template_declaration  KindGenericParam
// Traverses upward through parent nodes to find the template_declaration containing the current declaration
func (h *CppHandler) emitCppTemplateParams(declNode *sitter.Node, ownerID string, src []byte, filePath string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if declNode == nil {
		return
	}
	parent := declNode.Parent()
	if parent == nil {
		return
	}
	if parent.Type() != "template_declaration" {
		return
	}
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil || child.Type() != "template_parameter_list" {
			continue
		}
		for j := 0; j < int(child.NamedChildCount()); j++ {
			param := child.NamedChild(j)
			if param == nil {
				continue
			}
			paramName := cppTemplateParamName(param, src)
			if paramName == "" {
				continue
			}
			line := int(param.StartPoint().Row) + 1
			tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: filePath, TypeName: "", Name: paramName, IsResolved: true}
			tn.StartLine = line
			gpID := basetypes.ToNodeIDWithContext(tn, pc)
			paramNode := &basetypes.Node{
				ID: gpID, Kind: basetypes.KindGenericParam, Name: paramName,
				FilePath: filePath, StartLine: line, EndLine: line,
				Language: basetypes.LanguageCpp, StartCol: 0, EndCol: 0,
			}
			basetypes.ApplyParserContextToNode(paramNode, pc)
			result.AddNode(paramNode)

			toNode1 := basetypes.ToNode{ID: ownerID, IsResolved: true}
			edge1 := basetypes.MakeEdge(gpID, toNode1, basetypes.EdgeMemberOf, filePath, line)
			basetypes.ApplyParserContextToEdge(edge1, pc)
			result.AddEdge(edge1)

			// typed_as edge: C++ template parameters have no unified constraint syntax (typename/class/concept, etc.),C++ typename/class/concept
			// Falls back to TypeNameAny uniformly to ensure every template parameter has a type edge
			toNode2 := basetypes.ToNode{NodeKind: basetypes.KindType, Name: basetypes.TypeNameAny, Language: basetypes.LanguageCpp, IsResolved: false}
			edge2 := basetypes.MakeEdge(gpID, toNode2, basetypes.EdgeTypedAs, filePath, line)
			edge2.Source = basetypes.SourceUnknown
			edge2.Origin = basetypes.OriginASTInferred
			basetypes.ApplyParserContextToEdge(edge2, pc)
			result.AddEdge(edge2)
		}
	}
}

// cppTemplateParamName extracts the name of a single template parameter
// Supports type_parameter_declaration (typename T) and parameter_declaration (int N)typename Tparameter_declarationint N
// Note: tree-sitter-cpp's type_parameter_declaration has no name field; type_identifier is the first named child node  type_parameter_declaration  name type_identifier
func cppTemplateParamName(param *sitter.Node, src []byte) string {
	switch param.Type() {
	case "type_parameter_declaration":
		if nameNode := param.NamedChild(0); nameNode != nil && nameNode.Type() == "type_identifier" {
			return nameNode.Content(src)
		}
	case "parameter_declaration":
		if nameNode := param.ChildByFieldName("name"); nameNode != nil {
			return nameNode.Content(src)
		}
	}
	return ""
}
