package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJavaFunctionShape emits parameter nodes, return type edges, and generic parameter nodes for a method
func (h *JavaHandler) emitJavaFunctionShape(ownerID string, methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	if methodNode == nil {
		return
	}
	if params := javaFormalParameters(methodNode); params != nil {
		h.emitJavaParamNodes(ownerID, params, src, em, declLine)
	}
	if rt := javaReturnTypeRaw(methodNode, src); rt != "" {
		h.emitJavaReturnEdges(ownerID, rt, methodNode.ChildByFieldName("type"), src, declLine, em)
	}
	h.emitJavaGenericParamNodes(ownerID, methodNode, src, em, declLine)
}

// javaFormalParameters gets the formal parameters node of a method
func javaFormalParameters(methodNode *sitter.Node) *sitter.Node {
	return methodNode.ChildByFieldName("parameters")
}

// emitJavaParamNodes emits parameter nodes and related edges
func (h *JavaHandler) emitJavaParamNodes(ownerID string, params *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		decl := params.NamedChild(i)
		if decl == nil {
			continue
		}
		t := decl.Type()
		if t != "formal_parameter" && t != "spread_parameter" {
			continue
		}
		isVariadic := t == "spread_parameter"
		var name string
		if n := decl.ChildByFieldName("name"); n != nil {
			name = n.Content(src)
		}
		typeRaw := javaParameterDeclaredType(decl, src)
		// Some syntax structures (spread_parameter) wrap names in variable_declarator
		if name == "" {
			for j := 0; j < int(decl.NamedChildCount()); j++ {
				c := decl.NamedChild(j)
				if c == nil {
					continue
				}
				if c.Type() == "identifier" {
					name = c.Content(src)
					break
				}
				if c.Type() == "variable_declarator" {
					if vn := c.ChildByFieldName("name"); vn != nil {
						name = vn.Content(src)
						break
					}
				}
			}
		}
		if name == "" || name == "_" {
			continue
		}
		meta := map[string]any{basetypes.MetaPosition: basetypes.ParameterIndexFromZeroBased(pos)}
		if isVariadic {
			meta[basetypes.MetaVariadic] = true
		}
		if typeRaw != "" {
			meta[basetypes.MetaType] = typeRaw
		}
		startLine := int(decl.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, EndLine: int(decl.EndPoint().Row) + 1,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column), Language: basetypes.LanguageJava, Meta: meta,
		})
		result.AddNode(node)
		// EdgeParamOf edge (using ToNode)
		toNode1 := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge1 := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode1, Kind: basetypes.EdgeParamOf, Line: startLine, Origin: basetypes.OriginASTResolved})

		result.AddEdge(edge1)

		if typeRaw != "" {
			ref := javaDeclaredTypeRef(typeRaw)
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: node.ID, Kind: basetypes.EdgeTypedAs, Ref: ref, SourceFile: filePath, SourceNode: decl, Line: startLine, Origin: basetypes.OriginASTInferred})
			emitJavaCompositeTypeReferences(node.ID, ref, decl.ChildByFieldName("type"), src, em, startLine)
		}
		pos++
	}
}

// javaParameterDeclaredType preserves dimensions written after a Java parameter name.
func javaParameterDeclaredType(decl *sitter.Node, src []byte) string {
	if decl == nil {
		return ""
	}
	typeRaw := ""
	if ty := decl.ChildByFieldName("type"); ty != nil {
		typeRaw = strings.TrimSpace(ty.Content(src))
	}
	if decl.Type() == "spread_parameter" && typeRaw == "" {
		for i := 0; i < int(decl.NamedChildCount()); i++ {
			child := decl.NamedChild(i)
			if child != nil && (child.Type() == "type_identifier" || child.Type() == "generic_type" || child.Type() == "array_type") {
				typeRaw = strings.TrimSpace(child.Content(src))
				break
			}
		}
	}
	if dimensions := decl.ChildByFieldName("dimensions"); dimensions != nil {
		typeRaw += strings.Join(strings.Fields(dimensions.Content(src)), "")
	}
	return typeRaw
}

func emitJavaCompositeTypeReferences(from string, ref basetypes.DeclaredTypeRef, node *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	if ref.Annotation != basetypes.TypeAnnotationComposite || node == nil {
		return
	}
	if _, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: javaCompositeTypeNames(node, src), Raw: ref.Raw,
		Language: basetypes.LanguageJava, SourceFile: em.FilePath, SourceNode: node, Line: line,
	}); err != nil {
		panic(err)
	}
}

func javaCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "type_identifier", "scoped_type_identifier":
		return []string{canonicalizeJavaTypeRef(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		names = append(names, javaCompositeTypeNames(node.NamedChild(index), src)...)
	}
	return names
}

// javaReturnTypeRaw gets the raw return type text of a method
func javaReturnTypeRaw(methodNode *sitter.Node, src []byte) string {
	if rt := methodNode.ChildByFieldName("type"); rt != nil {
		raw := strings.TrimSpace(rt.Content(src))
		if dimensions := methodNode.ChildByFieldName("dimensions"); dimensions != nil {
			raw += strings.Join(strings.Fields(dimensions.Content(src)), "")
		}
		return raw
	}
	return ""
}

// emitJavaReturnEdges emits return type edges
func (h *JavaHandler) emitJavaReturnEdges(ownerID, returnText string, typeNode *sitter.Node, src []byte, line int, em *tsemitter.NodeEmitter) {
	if returnText == "" {
		return
	}
	position := 0
	ref := javaDeclaredTypeRef(returnText)
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref, SourceFile: em.FilePath, Line: line, ReturnPosition: &position, Origin: basetypes.OriginASTInferred})
	emitJavaCompositeTypeReferences(ownerID, ref, typeNode, src, em, line)
}

func javaDeclaredTypeRef(raw string) basetypes.DeclaredTypeRef {
	raw = strings.TrimSpace(raw)
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageJava}
	if raw == "" {
		return basetypes.DeclaredTypeRef{Annotation: basetypes.TypeAnnotationAbsent, Evidence: evidence, Reason: basetypes.TypeDecisionMissingAnnotation}
	}
	if strings.HasSuffix(raw, "[]") || strings.HasPrefix(raw, "?") || strings.Contains(raw, " & ") {
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: basetypes.DeclaredTypeShapeAnonymousComposite, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := canonicalizeJavaTypeRef(raw)
	shape := basetypes.DeclaredTypeShapeNamed
	if strings.Contains(raw, "<") {
		shape = basetypes.DeclaredTypeShapeNamedGeneric
	}
	return basetypes.DeclaredTypeRef{Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguageJava}, Classification: basetypes.UnresolvedTargetClassification(), Shape: shape, Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence, EmitEdge: name != "", Reason: basetypes.TypeDecisionUnresolvedTarget}
}

func (h *JavaHandler) emitJavaGenericParamNodes(ownerID string, methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	tparams := methodNode.ChildByFieldName("type_parameters")
	if tparams == nil {
		return
	}
	for i := 0; i < int(tparams.NamedChildCount()); i++ {
		tp := tparams.NamedChild(i)
		if tp == nil || tp.Type() != "type_parameter" {
			continue
		}
		var name, bound string
		for j := 0; j < int(tp.NamedChildCount()); j++ {
			c := tp.NamedChild(j)
			if c == nil {
				continue
			}
			if c.Type() == "type_identifier" && name == "" {
				name = c.Content(src)
			}
			if c.Type() == "type_bound" {
				bound = strings.TrimSpace(c.Content(src))
				bound = strings.TrimPrefix(bound, "extends ")
			}
		}
		if name == "" {
			continue
		}
		tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: filePath, TypeName: "", Name: name, IsResolved: true}
		tn.StartLine = line
		gpID := em.ToNodeID(tn)
		meta := map[string]any{}
		if bound != "" {
			meta[basetypes.MetaBound] = bound
		}
		result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: gpID, Kind: basetypes.KindGenericParam, Name: name,
			FilePath: filePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguageJava, Meta: meta,
		}))
		// EdgeMemberOf edge (using ToNode)
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line, Origin: basetypes.OriginASTResolved})

		result.AddEdge(edge)
		constraints := declare.GenericBoundNames(bound, "")
		for _, constraint := range constraints {
			canonical := canonicalizeJavaTypeRef(constraint)
			if canonical == "" {
				continue
			}
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: canonical, Language: basetypes.LanguageJava, IsResolved: false}
			if bound != "" {
				edgeExtends := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode, Kind: basetypes.EdgeExtends, Line: line, Origin: basetypes.OriginASTInferred, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

				result.AddEdge(edgeExtends)
			}
			declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{From: gpID, Kind: basetypes.EdgeTypedAs, Ref: javaDeclaredTypeRef(constraint), SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred})
		}
	}
}
