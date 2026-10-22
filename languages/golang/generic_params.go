package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoGenericParamNodes emits generic type parameter nodes.
// Supports Go 1.18+ generics: func Foo[T any](x T) and type Bar[T any]
// Each generic param node includes:
//   - typed_as edge(s) pointing to each constraint type name
//   - meta.bound: raw constraint text (e.g. "~int | ~float64")
//
// Union constraints (e.g. [T ~int | ~float64]) emit one typed_as edge per type.
func (h *GoHandler) emitGoGenericParamNodes(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if declNode == nil {
		return
	}
	typeParams := declNode.ChildByFieldName("type_parameters")
	if typeParams == nil {
		return
	}
	for i := 0; i < int(typeParams.NamedChildCount()); i++ {
		param := typeParams.NamedChild(i)
		if param == nil || param.Type() != "type_parameter_declaration" {
			continue
		}
		constraints := collectGoTypeConstraints(param, src)
		bound := extractGoTypeParamBound(param, src)
		for _, name := range goTypeParameterDeclarationNames(param, src) {
			meta := map[string]any{}
			if bound != "" {
				meta[basetypes.MetaBound] = bound
			}
			node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				Kind: basetypes.KindGenericParam, Name: name, StartLine: line, EndLine: line,
				Language: basetypes.LanguageGo, Meta: meta,
			})
			paramID := node.ID
			em.Result.AddNode(node)
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: paramID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
				Kind: basetypes.EdgeMemberOf, Line: line,
			}))
			for _, c := range constraints {
				ref := basetypes.DeclaredTypeRef{Raw: c, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: c, Language: basetypes.LanguageGo}, Classification: basetypes.UnresolvedTargetClassification(), Shape: basetypes.DeclaredTypeShapeNamed, Annotation: basetypes.TypeAnnotationExplicit, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageGo}, EmitEdge: true, Reason: basetypes.TypeDecisionUnresolvedTarget}
				declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: paramID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: em.FilePath, SourceNode: param, Line: line, Origin: basetypes.OriginASTInferred})
			}
		}
	}
}

// goTypeParameterDeclarationNames returns every name in one grouped generic declaration.
func goTypeParameterDeclarationNames(param *sitter.Node, src []byte) []string {
	if param == nil {
		return nil
	}
	typeNode := param.ChildByFieldName("type")
	names := make([]string, 0, param.NamedChildCount())
	for i := 0; i < int(param.NamedChildCount()); i++ {
		child := param.NamedChild(i)
		if child == nil || child == typeNode || child.Type() != "identifier" {
			continue
		}
		if name := child.Content(src); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// collectGoTypeConstraints collects all identifiable type names from a generic
// parameter's constraint subtree by walking ALL type_identifier and
// qualified_type nodes recursively. Examples:
//
//	[T any]              -> ["any"]
//	[T io.Reader]        -> ["Reader"]
//	[T ~int | ~float64]  -> ["int", "float64"]
//	[T Comparable[T]]    -> ["Comparable"]
func collectGoTypeConstraints(param *sitter.Node, src []byte) []string {
	if param == nil {
		return nil
	}
	parameterNames := map[string]struct{}{}
	for _, name := range goTypeParameterDeclarationNames(param, src) {
		parameterNames[name] = struct{}{}
	}
	var names []string
	seen := map[string]bool{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		switch n.Type() {
		case "type_identifier":
			name := n.Content(src)
			if _, parameterName := parameterNames[name]; name != "" && !parameterName && !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		case "qualified_type":
			if nameNode := n.ChildByFieldName("name"); nameNode != nil {
				name := nameNode.Content(src)
				if name != "" && !seen[name] {
					seen[name] = true
					names = append(names, name)
				}
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(param)
	return names
}

// goTypeParamNames extracts the list of generic parameter names from a declaration node.
func goTypeParamNames(declNode *sitter.Node, src []byte) []string {
	if declNode == nil {
		return nil
	}
	typeParams := declNode.ChildByFieldName("type_parameters")
	if typeParams == nil {
		return nil
	}
	var names []string
	for i := 0; i < int(typeParams.NamedChildCount()); i++ {
		param := typeParams.NamedChild(i)
		if param == nil || param.Type() != "type_parameter_declaration" {
			continue
		}
		names = append(names, goTypeParameterDeclarationNames(param, src)...)
	}
	return names
}

// extractGoTypeParamBound extracts the raw constraint text for meta.bound.
func extractGoTypeParamBound(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	for i := 0; i < int(param.NamedChildCount()); i++ {
		child := param.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier":
			return child.Content(src)
		case "constraint", "type_constraint":
			return child.Content(src)
		}
	}
	return ""
}
