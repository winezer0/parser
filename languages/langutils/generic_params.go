package langutils

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// EmitGenericParams emits KindGenericParam nodes for each type parameter
// found under the given type_parameters AST node, with typed_as edges.
// typeParamsNode should be the node obtained via ChildByFieldName("type_parameters").
// Each child of typeParamsNode is expected to have a ChildByFieldName("name").
// paramTypeName is the tree-sitter node type for a single type parameter
// (e.g. "type_parameter", "type_parameter_declaration").
func EmitGenericParams(ownerID string, typeParamsNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int, paramTypeName string) {
	if typeParamsNode == nil {
		return
	}
	for i := 0; i < int(typeParamsNode.NamedChildCount()); i++ {
		child := typeParamsNode.NamedChild(i)
		if child == nil || child.Type() != paramTypeName {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(src)
		if name == "" {
			continue
		}
		paramID := ownerID + "#tparam:" + name

		// Try to extract constraint type name
		constraint := extractFirstTypeName(child, src)

		em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
			ID: basetypes.NodeString(paramID), Kind: basetypes.KindGenericParam, Name: name,
			FilePath: em.FilePath, StartLine: line, EndLine: line,
			Language: em.Language,
		})
		em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(paramID), To: basetypes.NodeString(ownerID),
			Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: line,
		})
		if constraint == "" {
			constraint = basetypes.TypeNameAny
		}
		toNode := basetypes.MakeToNodeTYPE("", constraint, "")
		edge := basetypes.MakeEdge(basetypes.NodeString(paramID), toNode, basetypes.EdgeTypedAs, em.FilePath, line)
		edge.Origin = basetypes.OriginASTInferred
		em.Result.Edges = append(em.Result.Edges, edge)
	}
}

// extractFirstTypeName walks a type parameter's constraint subtree and returns
// the first identifiable type name (type_identifier content or qualified_type name).
func extractFirstTypeName(paramNode *sitter.Node, src []byte) string {
	if paramNode == nil {
		return ""
	}
	var walk func(*sitter.Node) string
	walk = func(n *sitter.Node) string {
		if n == nil {
			return ""
		}
		switch n.Type() {
		case "type_identifier":
			return n.Content(src)
		case "qualified_type":
			if nameNode := n.ChildByFieldName("name"); nameNode != nil {
				return nameNode.Content(src)
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			if name := walk(n.NamedChild(i)); name != "" {
				return name
			}
		}
		return ""
	}
	return walk(paramNode)
}
