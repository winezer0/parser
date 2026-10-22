package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitCppTemplateParams extracts template parameters from template_declaration and generates KindGenericParam nodes  template_declaration  KindGenericParam
// Traverses upward through parent nodes to find the template_declaration containing the current declaration
func (h *CppHandler) emitCppTemplateParams(declNode *sitter.Node, ownerID string, src []byte, filePath string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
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
			gpID := em.ToNodeID(basetypes.ToNode{
				NodeKind: basetypes.KindGenericParam, FilePath: filePath,
				Name: paramName, StartLine: line, IsResolved: true,
			})
			meta := map[string]any{}
			if constraint := cppTemplateParamConstraint(param, src); constraint != "" {
				meta[basetypes.MetaBound] = constraint
			}
			paramNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				ID: gpID, Kind: basetypes.KindGenericParam, Name: paramName, FilePath: filePath,
				StartLine: line, EndLine: line, Language: basetypes.LanguageCpp,
				StartCol: 0, EndCol: 0, Meta: meta,
			})
			result.AddNode(paramNode)

			toNode1 := basetypes.ToNode{ID: ownerID, IsResolved: true}
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: paramNode.ID, To: toNode1, Kind: basetypes.EdgeMemberOf, Line: line}))

			constraint := cppTemplateParamConstraint(param, src)
			constraints := declare.GenericBoundNames(constraint, "")
			for _, constraintName := range constraints {
				declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: paramNode.ID, Kind: basetypes.EdgeTypedAs, Ref: cppDeclaredTypeRef(constraintName, constraintName), SourceFile: filePath, SourceNode: param, Line: line, Origin: basetypes.OriginASTInferred})
			}
		}
	}
}

// cppTemplateParamName extracts a template parameter name.

func cppTemplateParamName(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	for _, field := range []string{"name", "declarator"} {
		if named := param.ChildByFieldName(field); named != nil {
			if named.Type() == "identifier" || named.Type() == "type_identifier" {
				return named.Content(src)
			}
			if field == "declarator" {
				return cppExtractDeclaratorName(named, src)
			}
		}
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
