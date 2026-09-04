package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
		h.emitJavaReturnEdges(ownerID, rt, declLine, em)
	}
	h.emitJavaGenericParamNodes(ownerID, methodNode, src, em, declLine)
}

// javaFormalParameters gets the formal parameters node of a method
func javaFormalParameters(methodNode *sitter.Node) *sitter.Node {
	if p := methodNode.ChildByFieldName("parameters"); p != nil {
		return p
	}
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c != nil && c.Type() == "formal_parameters" {
			return c
		}
	}
	return nil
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
		var name, typeRaw string
		if n := decl.ChildByFieldName("name"); n != nil {
			name = n.Content(src)
		}
		if ty := decl.ChildByFieldName("type"); ty != nil {
			typeRaw = strings.TrimSpace(ty.Content(src))
		}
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
		meta := map[string]any{basetypes.MetaPosition: pos}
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
		node := &basetypes.Node{
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(decl.EndPoint().Row) + 1,
			StartCol:  int(decl.StartPoint().Column),
			Language:  basetypes.LanguageJava,
			Meta:      meta,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		// EdgeParamOf edge (using ToNode)
		toNode1 := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge1 := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode1, Kind: basetypes.EdgeParamOf, Line: startLine})
		edge1.Origin = basetypes.OriginASTResolved
		result.AddEdge(em.PrepareEdge(edge1))

		if canon := canonicalizeJavaTypeRef(typeRaw); canon != "" && !isJavaPrimitive(canon) {
			// EdgeTypedAs edge (using ToNode)
			toNode2 := basetypes.ToNode{NodeKind: basetypes.KindType, Name: canon, Language: basetypes.LanguageJava, IsResolved: false}
			edge2 := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode2, Kind: basetypes.EdgeTypedAs, Line: startLine})
			edge2.ResolutionState = basetypes.ResolutionUnresolved
			edge2.Origin = basetypes.OriginASTInferred
			result.AddEdge(em.PrepareEdge(edge2))
		}
		pos++
	}
}

// javaReturnTypeRaw gets the raw return type text of a method
func javaReturnTypeRaw(methodNode *sitter.Node, src []byte) string {
	if rt := methodNode.ChildByFieldName("type"); rt != nil {
		return strings.TrimSpace(rt.Content(src))
	}
	return ""
}

// emitJavaReturnEdges emits return type edges
func (h *JavaHandler) emitJavaReturnEdges(ownerID, returnText string, line int, em *tsemitter.NodeEmitter) {
	result := em.Result
	if returnText == "" {
		return
	}
	t := canonicalizeJavaTypeRef(returnText)
	if t == "" || isJavaPrimitive(t) {
		return
	}
	// EdgeReturns edge (using ToNode)
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: t, Language: basetypes.LanguageJava, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeReturns, Line: line, Meta: map[string]any{basetypes.MetaPosition: 0}})
	edge.ResolutionState = basetypes.ResolutionUnresolved
	edge.Origin = basetypes.OriginASTInferred
	result.AddEdge(em.PrepareEdge(edge))
}

// emitJavaGenericParamNodes emits generic parameter nodes
func (h *JavaHandler) emitJavaGenericParamNodes(ownerID string, methodNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	tparams := methodNode.ChildByFieldName("type_parameters")
	if tparams == nil {
		// Look for unnamed type_parameters child node
		for i := 0; i < int(methodNode.NamedChildCount()); i++ {
			c := methodNode.NamedChild(i)
			if c != nil && c.Type() == "type_parameters" {
				tparams = c
				break
			}
		}
	}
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
		gpID := basetypes.ToNodeIDWithContext(tn, pc)
		meta := map[string]any{}
		if bound != "" {
			meta[basetypes.MetaBound] = bound
		}
		node := &basetypes.Node{
			ID:        gpID,
			Kind:      basetypes.KindGenericParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: line,
			EndLine:   line,
			Language:  basetypes.LanguageJava,
			Meta:      meta,
		}
		result.AddNode(node)
		// EdgeMemberOf edge (using ToNode)
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: line})
		edge.Origin = basetypes.OriginASTResolved
		result.AddEdge(em.PrepareEdge(edge))
		constraints := langutils.GenericBoundNames(bound, "")
		if len(constraints) == 0 {
			constraints = []string{basetypes.TypeNameAny}
		}
		for _, constraint := range constraints {
			canonical := canonicalizeJavaTypeRef(constraint)
			if canonical == "" {
				continue
			}
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: canonical, Language: basetypes.LanguageJava, IsResolved: false}
			if bound != "" {
				edgeExtends := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode, Kind: basetypes.EdgeExtends, Line: line})
				edgeExtends.ResolutionState = basetypes.ResolutionUnresolved
				edgeExtends.Origin = basetypes.OriginASTInferred
				result.AddEdge(em.PrepareEdge(edgeExtends))
			}
			edgeTypedAs := em.Edge(tsemitter.EdgeSpec{From: gpID, To: toNode, Kind: basetypes.EdgeTypedAs, Line: line})
			edgeTypedAs.ResolutionState = basetypes.ResolutionUnresolved
			edgeTypedAs.Origin = basetypes.OriginASTInferred
			result.AddEdge(em.PrepareEdge(edgeTypedAs))
		}
	}
}
