package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoGenericParamNodes emits generic type parameter nodes.
// Supports Go 1.18+ generics: func Foo[T any](x T) and type Bar[T any]
// Each generic param node includes:
//   - typed_as edge(s) pointing to each constraint type name
//   - meta.bound: raw constraint text (e.g. "~int | ~float64")
//
// Union constraints (e.g. [T ~int | ~float64]) emit one typed_as edge per type.
func emitGoGenericParamNodes(ownerID string, declNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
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
		nameNode := param.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(src)
		if name == "" {
			continue
		}
		paramID := ownerID + "#tparam:" + name

		constraints := collectGoTypeConstraints(param, src)
		bound := extractGoTypeParamBound(param, src)

		meta := map[string]any{}
		if bound != "" {
			meta["bound"] = bound
		}
		em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
			ID: basetypes.NodeString(paramID), Kind: basetypes.KindGenericParam, Name: name,
			FilePath: em.FilePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguageGo, Meta: meta,
		})
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(paramID), To: basetypes.NodeString(ownerID),
			Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: line,
		})
		if len(constraints) == 0 {
			constraints = []string{basetypes.TypeNameAny}
		}
		for _, c := range constraints {
			toNode := basetypes.MakeToNodeTYPE("", c, "")
			edge := basetypes.MakeEdge(basetypes.NodeString(paramID), toNode, basetypes.EdgeTypedAs, em.FilePath, line)
			edge.Origin = basetypes.OriginASTInferred
			em.Result.Edges = append(em.Result.Edges, edge)
		}
	}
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
			if name != "" && !seen[name] {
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
		nameNode := param.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(src)
		if name != "" {
			names = append(names, name)
		}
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
