package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitTSFunctionShapeSubGraph emits subgraph nodes and edges for TypeScript function signatures:
//   - KindGenericParam node + EdgeMemberOf (generic parameters)
//   - KindParam node + EdgeParamOf + EdgeTypedAs (parameters)
//   - EdgeReturns (return type)
//
// keep emitTSFunctionShape (metadata filling) running independently, without interference
func (h *TSHandler) emitTSFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	if declNode == nil {
		return
	}
	// locate the actual function shape node (with parameters)
	callable := tsCallableNode(declNode)
	if callable == nil {
		return
	}
	if params := tsParamsList(callable); params != nil {
		h.emitTSParamNodes(ownerID, params, src, em, declLine)
	}
	if rt := tsReturnTypeRaw(callable, src); rt != "" {
		h.emitTSReturnEdges(ownerID, rt, tsReturnAnnotationNode(callable), src, declLine, em)
	}
	h.emitTSGenericParamNodes(ownerID, callable, src, em, declLine)
}

func (h *TSHandler) emitTSFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	node = tsCallableShapeNode(node)
	if node == nil || target == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := tsParamNames(node, src); len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	if ret := tsReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

// emitTSParamNodes iterates the parameter list, emitting KindParam node + EdgeParamOf + EdgeTypedAs for each parameter
func (h *TSHandler) emitTSParamNodes(ownerID string, params *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	if params == nil {
		return
	}
	pos := 0
	count := int(params.NamedChildCount())
	if params.Type() == "identifier" {
		count = 1
	}
	for i := 0; i < count; i++ {
		decl := params
		if params.Type() != "identifier" {
			decl = params.NamedChild(i)
		}
		if decl == nil {
			continue
		}
		t := decl.Type()
		switch t {
		case "required_parameter", "optional_parameter", "identifier":
			// fall through
		default:
			continue
		}
		isVariadic := false
		if pat := decl.ChildByFieldName("pattern"); pat != nil && pat.Type() == "rest_pattern" {
			isVariadic = true
		}
		name := tsParamName(decl, src)
		if name == "" || name == "_" {
			continue
		}
		typeName := tsParamTypeRaw(decl, src)
		startLine := int(decl.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		publicPos := basetypes.ParameterIndexFromZeroBased(pos)
		paramID := tsParamNodeID(name, publicPos, filePath, startLine, basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column), em)
		meta := map[string]any{basetypes.MetaPosition: publicPos}
		if isVariadic {
			meta[basetypes.MetaVariadic] = true
		}
		if typeName != "" {
			meta[basetypes.MetaType] = typeName
		}
		typeRef := tsDeclaredTypeRef(typeName)
		for key, value := range declare.DeclaredTypeMetadata(typeRef) {
			meta[key] = value
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: paramID, Kind: basetypes.KindParam, Name: name, FilePath: filePath,
			StartLine: startLine, StartCol: basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column),
			EndLine: int(decl.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(decl.EndPoint().Column),
			Language: "typescript", Meta: meta,
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: paramID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
			From: paramID, Kind: basetypes.EdgeTypedAs, Ref: typeRef,
			SourceFile: filePath, Line: startLine, Origin: basetypes.OriginASTInferred,
		})
		emitTSCompositeTypeReferences(paramID, decl.ChildByFieldName("type"), typeName, src, em, startLine, typeRef)
		pos++
	}
}

// emitTSReturnEdges emits one edge for a named outer return type.
func (h *TSHandler) emitTSReturnEdges(ownerID, returnText string, typeNode *sitter.Node, src []byte, line int, em *tsemitter.NodeEmitter) {
	position := 0
	ref := tsDeclaredTypeRef(returnText)
	declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
		From: ownerID, Kind: basetypes.EdgeReturns, Ref: ref,
		SourceFile: em.FilePath, Line: line, ReturnPosition: &position,
		Origin: basetypes.OriginASTInferred,
	})
	emitTSCompositeTypeReferences(ownerID, typeNode, returnText, src, em, line, ref)
}

func tsReturnAnnotationNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	annotation := node.ChildByFieldName("return_type")
	if annotation != nil && annotation.NamedChildCount() > 0 {
		return annotation.NamedChild(0)
	}
	return nil
}

func emitTSCompositeTypeReferences(from string, typeNode *sitter.Node, raw string, src []byte, em *tsemitter.NodeEmitter, line int, ref basetypes.DeclaredTypeRef) {
	if ref.Annotation != basetypes.TypeAnnotationComposite || typeNode == nil {
		return
	}
	_, err := declare.EmitDeclaredTypeReferences(em, declare.DeclaredTypeReferenceSpec{
		From: from, Names: tsCompositeTypeNames(typeNode, src), Raw: raw,
		Language: basetypes.LanguageTypeScript, SourceFile: em.FilePath, SourceNode: typeNode, Line: line,
	})
	if err != nil {
		panic(err)
	}
}

func tsCompositeTypeNames(node *sitter.Node, src []byte) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "type_identifier", "nested_type_identifier":
		return []string{strings.TrimSpace(node.Content(src))}
	}
	names := make([]string, 0, node.NamedChildCount())
	for i := 0; i < int(node.NamedChildCount()); i++ {
		names = append(names, tsCompositeTypeNames(node.NamedChild(i), src)...)
	}
	return names
}

func tsDeclaredTypeRef(raw string) basetypes.DeclaredTypeRef {
	raw = tsNormalizeTypeAnnotation(raw)
	if raw == "" {
		return basetypes.DeclaredTypeRef{Annotation: basetypes.TypeAnnotationAbsent, Evidence: basetypes.TypeEvidence{Level: basetypes.TypeEvidenceUnavailable, Source: basetypes.TypeEvidenceSourceFallback, Language: basetypes.LanguageTypeScript}, Reason: basetypes.TypeDecisionMissingAnnotation}
	}
	evidence := basetypes.TypeEvidence{Level: basetypes.TypeEvidenceDeclared, Source: basetypes.TypeEvidenceSourceASTAnnotation, Language: basetypes.LanguageTypeScript}
	if tsCompositeDeclaredType(raw) {
		shape := basetypes.DeclaredTypeShapeAnonymousComposite
		if len(splitTSUnionType(raw)) > 1 {
			shape = basetypes.DeclaredTypeShapeUnion
			if strings.Contains(raw, "&") {
				shape = basetypes.DeclaredTypeShapeIntersection
			}
		}
		return basetypes.DeclaredTypeRef{Raw: raw, Shape: shape, Annotation: basetypes.TypeAnnotationComposite, Evidence: evidence, Reason: basetypes.TypeDecisionCompositeType}
	}
	name := raw
	shape := basetypes.DeclaredTypeShapeNamed
	if index := strings.IndexByte(name, '<'); index > 0 && strings.HasSuffix(name, ">") {
		name = strings.TrimSpace(name[:index])
		shape = basetypes.DeclaredTypeShapeNamedGeneric
	}
	return basetypes.DeclaredTypeRef{
		Raw: raw, Target: basetypes.ToNode{NodeKind: basetypes.KindType, Name: name, Language: basetypes.LanguageTypeScript},
		Classification: basetypes.UnresolvedTargetClassification(), Shape: shape,
		Annotation: basetypes.TypeAnnotationExplicit, Evidence: evidence,
		EmitEdge: true, Reason: basetypes.TypeDecisionUnresolvedTarget,
	}
}

func tsCompositeDeclaredType(raw string) bool {
	if len(splitTSUnionType(raw)) > 1 || strings.HasSuffix(raw, "[]") {
		return true
	}
	trimmed := strings.TrimSpace(raw)
	return strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{") ||
		strings.Contains(trimmed, "=>") || strings.HasPrefix(trimmed, "(")
}

// emitTSGenericParamNodes emits generic parameter nodes (KindGenericParam) + EdgeMemberOf + EdgeTypedAs
func (h *TSHandler) emitTSGenericParamNodes(ownerID string, decl *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	tparams := tsTypeParams(decl, src)
	if len(tparams) == 0 {
		return
	}
	for _, tp := range tparams {
		name := tp["name"]
		if name == "" {
			continue
		}
		tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: filePath, TypeName: "", Name: name, IsResolved: true}
		tn.StartLine = line
		gpID := em.ToNodeID(tn)
		meta := map[string]any{}
		if b := tp["bound"]; b != "" {
			meta[basetypes.MetaBound] = b
		}
		if d := tp["default"]; d != "" {
			meta[basetypes.MetaDefault] = d
		}
		result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			ID: gpID, Kind: basetypes.KindGenericParam, Name: name, FilePath: filePath,
			StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column), EndLine: line,
			EndCol: basetypes.SourceColumnFromTreeSitterColumn(decl.StartPoint().Column) + len(name), Language: "typescript", Meta: meta,
		}))
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: gpID, To: basetypes.ToNodeFromID(ownerID), Kind: basetypes.EdgeMemberOf,
			SourceFile: filePath, Line: line, Origin: basetypes.OriginASTResolved,
		}))
		// generic constraint type reference: <T extends SomeType> where SomeType is the typed_as target
		if b := tp["bound"]; b != "" {
			for _, boundName := range declare.GenericBoundNames(b, "") {
				declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
					From: gpID, Kind: basetypes.EdgeTypedAs, Ref: tsDeclaredTypeRef(boundName),
					SourceFile: filePath, Line: line, Origin: basetypes.OriginASTInferred,
				})
			}
		}
	}
}

func tsParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil && node.Type() == "arrow_function" {
		if param := node.ChildByFieldName("parameter"); param != nil {
			return []string{param.Content(src)}
		}
	}
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0, int(paramsNode.NamedChildCount()))
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil {
			continue
		}
		name := tsParamName(param, src)
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func tsCallableShapeNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.ChildByFieldName("parameters") != nil || (node.Type() == "arrow_function" && node.ChildByFieldName("parameter") != nil) {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if found := tsCallableShapeNode(child); found != nil && (found.ChildByFieldName("parameters") != nil || (found.Type() == "arrow_function" && found.ChildByFieldName("parameter") != nil)) {
			return found
		}
	}
	return node
}

func tsReturnType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("return_type")
	if typeNode == nil {
		typeNode = node.ChildByFieldName("type")
	}
	if typeNode == nil {
		return ""
	}
	return tsNormalizeTypeAnnotation(typeNode.Content(src))
}

func tsNormalizeTypeAnnotation(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, ":")
	return strings.TrimSpace(raw)
}
