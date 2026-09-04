package cpp

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppTemplateParams extracts template parameters from template_declaration and generates KindGenericParam nodes  template_declaration  KindGenericParam
// Traverses upward through parent nodes to find the template_declaration containing the current declaration
func (h *CppHandler) emitCppTemplateParams(declNode *sitter.Node, ownerID string, src []byte, filePath string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageCpp, result)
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
			meta := map[string]any{}
			if constraint := cppTemplateParamConstraint(param, src); constraint != "" {
				meta[basetypes.MetaBound] = constraint
			}
			paramNode := &basetypes.Node{
				ID: gpID, Kind: basetypes.KindGenericParam, Name: paramName,
				FilePath: filePath, StartLine: line, EndLine: line,
				Language: basetypes.LanguageCpp, StartCol: 0, EndCol: 0, Meta: meta,
			}
			basetypes.ApplyParserContextToNode(paramNode, pc)
			result.AddNode(paramNode)

			toNode1 := basetypes.ToNode{ID: ownerID, IsResolved: true}
			edge1 := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode1, Kind: basetypes.EdgeMemberOf, Line: line})
			basetypes.ApplyParserContextToEdge(edge1, pc)
			result.AddEdge(edge1)

			constraint := cppTemplateParamConstraint(param, src)
			constraints := langutils.GenericBoundNames(constraint, "")
			if len(constraints) == 0 {
				constraints = []string{basetypes.TypeNameAny}
			}
			for _, constraintName := range constraints {
				toNode2 := basetypes.ToNode{NodeKind: basetypes.KindType, Name: constraintName, Language: basetypes.LanguageCpp, IsResolved: false}
				edge2 := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode2, Kind: basetypes.EdgeTypedAs, Line: line})
				edge2.ResolutionState = basetypes.ResolutionUnresolved
				edge2.Origin = basetypes.OriginASTInferred
				basetypes.ApplyParserContextToEdge(edge2, pc)
				result.AddEdge(edge2)
			}
		}
	}
}

// cppTemplateParamName extracts the name of a single template parameter
// Supports type_parameter_declaration (typename T) and parameter_declaration (int N)typename Tparameter_declarationint N
// Note: tree-sitter-cpp's type_parameter_declaration has no name field; type_identifier is the first named child node  type_parameter_declaration  name type_identifier
func cppTemplateParamName(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	text := strings.TrimSpace(param.Content(src))
	if index := strings.Index(text, "="); index >= 0 {
		text = strings.TrimSpace(text[:index])
	}
	fields := strings.Fields(text)
	if param.Type() != "parameter_declaration" && len(fields) >= 2 {
		return strings.Trim(fields[len(fields)-1], "&*")
	}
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

// cppTemplateParamConstraint extracts a named concept constraint when present.
func cppTemplateParamConstraint(param *sitter.Node, src []byte) string {
	if param == nil || param.Type() == "parameter_declaration" {
		return ""
	}
	text := strings.TrimSpace(param.Content(src))
	if index := strings.Index(text, "="); index >= 0 {
		text = strings.TrimSpace(text[:index])
	}
	fields := strings.Fields(text)
	if len(fields) >= 2 && fields[0] != "typename" && fields[0] != "class" {
		return strings.Trim(fields[0], "&*")
	}
	for parent := param.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() != "template_declaration" {
			continue
		}
		templateText := strings.TrimSpace(parent.Content(src))
		requiresIndex := strings.Index(templateText, "requires")
		if requiresIndex < 0 {
			return ""
		}
		constraintText := strings.TrimSpace(templateText[requiresIndex+len("requires"):])
		if index := strings.IndexAny(constraintText, "<({\n"); index >= 0 {
			constraintText = constraintText[:index]
		}
		return strings.TrimSpace(constraintText)
	}
	return ""
}
