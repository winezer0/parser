package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// EmitGenericParams emits KindGenericParam nodes for each type parameter
// found under the given type_parameters AST node, with typed_as edges.
// typeParamsNode should be the node obtained via ChildByFieldName("type_parameters").
// Each child of typeParamsNode is expected to have a ChildByFieldName("name").
// paramTypeName is the tree-sitter node type for a single type parameter
// (e.g. "type_parameter", "type_parameter_declaration").
func EmitGenericParams(ownerID string, typeParamsNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int, paramTypeName string) {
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
		tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: em.FilePath, TypeName: "", Name: name, IsResolved: true}
		tn.StartLine = line
		paramID := em.ToNodeID(tn)

		// Try to extract constraint type name
		constraint := extractFirstTypeName(child, src)
		bound := extractGenericBoundText(child, src)

		var paramMeta map[string]any
		if bound != "" {
			paramMeta = map[string]any{basetypes.MetaBound: bound}
		}
		paramNode := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindGenericParam, Name: name, StartLine: line, EndLine: line, Language: em.Language, Meta: paramMeta})
		em.Result.AddNode(paramNode)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: paramNode.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: line,
		}))
		constraints := genericBoundNames(bound, constraint)
		for _, constraintName := range constraints {
			ref := basetypes.DeclaredTypeRef{Raw: constraintName, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: constraintName, Language: em.Language}, Classification: basetypes.UnresolvedTargetClassification(), Shape: basetypes.DeclaredTypeShapeNamed, Annotation: basetypes.TypeAnnotationExplicit, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: "ast_annotation", Language: em.Language}, EmitEdge: true, Reason: basetypes.TypeDecisionUnresolvedTarget}
			MustEmitDeclaredTypeEdge(em, DeclaredTypeEdgeSpec{From: paramID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: em.FilePath, SourceNode: child, Line: line, Origin: basetypes.OriginASTInferred})
		}
	}
}

// extractGenericBoundText preserves the source-level bound when the grammar does not expose a type node.

func extractGenericBoundText(paramNode *sitter.Node, src []byte) string {
	if paramNode == nil {
		return ""
	}
	text := strings.TrimSpace(paramNode.Content(src))
	colon := strings.Index(text, ":")
	if colon < 0 {
		return ""
	}
	bound := strings.TrimSpace(text[colon+1:])
	bound = strings.TrimSuffix(bound, ">")
	return strings.TrimSpace(bound)
}

// firstGenericBoundName returns the first simple bound from a composite constraint.
func firstGenericBoundName(bound string) string {
	if bound == "" {
		return ""
	}
	for _, part := range strings.FieldsFunc(bound, func(r rune) bool {
		return r == '+' || r == '&' || r == ','
	}) {
		name := strings.TrimSpace(part)
		if name != "" {
			return name
		}
	}
	return ""
}

// genericBoundNames splits source-level composite constraints into independently
// queryable type constraints while preserving the complete bound in metadata.
func genericBoundNames(bound, first string) []string {
	bound = strings.TrimSpace(bound)
	if bound == "" {
		if first == "" {
			return nil
		}
		return []string{first}
	}
	var names []string
	depth := 0
	start := 0
	flush := func(raw string) {
		name := strings.TrimSpace(raw)
		name = strings.TrimLeft(name, "~? ")
		name = strings.TrimSpace(name)
		if name == "" || name == "class" || name == "struct" || name == "new()" || name == "notnull" || name == "unmanaged" {
			return
		}
		for _, existing := range names {
			if existing == name {
				return
			}
		}
		names = append(names, name)
	}
	for index, r := range bound {
		switch r {
		case '<', '(', '[', '{':
			depth++
		case '>', ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '+', '&', '|', ',':
			if depth == 0 {
				flush(bound[start:index])
				start = index + 1
			}
		}
	}
	flush(bound[start:])
	if len(names) == 0 && first != "" {
		return []string{first}
	}
	return names
}

// GenericBoundNames returns independently queryable type names from a raw
// generic constraint. The raw constraint remains available through MetaBound;
// this helper only defines the canonical typed_as projection.
func GenericBoundNames(bound, first string) []string {
	return genericBoundNames(bound, first)
}

// extractFirstTypeName walks a type parameter's constraint subtree and returns
// the first identifiable type name (type_identifier content or qualified_type name).
func extractFirstTypeName(paramNode *sitter.Node, src []byte) string {
	if paramNode == nil {
		return ""
	}
	nameNode := paramNode.ChildByFieldName("name")
	var walk func(*sitter.Node) string
	walk = func(n *sitter.Node) string {
		if n == nil {
			return ""
		}
		if nameNode != nil && n.Equal(nameNode) {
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
