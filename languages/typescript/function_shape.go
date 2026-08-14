package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
		h.emitTSReturnEdges(ownerID, rt, declLine, em)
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
	pc := em.Context
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		decl := params.NamedChild(i)
		if decl == nil {
			continue
		}
		t := decl.Type()
		switch t {
		case "required_parameter", "optional_parameter":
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
		paramID := tsParamNodeID(name, pos, filePath, declLine, pc)
		meta := map[string]any{basetypes.MetaPosition: pos}
		if isVariadic {
			meta[basetypes.MetaVariadic] = true
		}
		if typeName != "" {
			meta[basetypes.MetaType] = typeName
		}
		startLine := int(decl.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			StartCol:  int(decl.StartPoint().Column),
			EndLine:   int(decl.EndPoint().Row) + 1,
			EndCol:    int(decl.EndPoint().Column),
			Language:  "typescript",
			Meta:      meta,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		// use TypeNameAny as fallback when no type annotation exists, so downstream resolver triggers type inference
		typedTarget := basetypes.TypeNameAny
		if canon := canonicalizeTSTypeRef(typeName); canon != "" {
			typedTarget = canon
		}
		edgeTypedAs := &basetypes.Edge{
			From:       paramID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: typedTarget, IsResolved: false}, pc),
			Kind:       basetypes.EdgeTypedAs,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(em.PrepareEdge(edgeTypedAs))
		pos++
	}
}

// emitTSReturnEdges parses return type annotations, emitting EdgeReturns for each top-level type
func (h *TSHandler) emitTSReturnEdges(ownerID, returnText string, line int, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	if returnText == "" {
		return
	}
	// ponytail: removed isTSPrimitive filter, all types now emit returns edges
	for i, raw := range splitTSUnionType(returnText) {
		t := canonicalizeTSTypeRef(raw)
		if t == "" {
			continue
		}
		edgeReturns := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: t, IsResolved: false}, pc),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaPosition: i,
			},
		}
		result.AddEdge(em.PrepareEdge(edgeReturns))
	}
}

// emitTSGenericParamNodes emits generic parameter nodes (KindGenericParam) + EdgeMemberOf + EdgeTypedAs
func (h *TSHandler) emitTSGenericParamNodes(ownerID string, decl *sitter.Node, src []byte, em *tsemitter.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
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
		gpID := basetypes.ToNodeIDWithContext(tn, pc)
		meta := map[string]any{}
		if b := tp["bound"]; b != "" {
			meta[basetypes.MetaBound] = b
		}
		if d := tp["default"]; d != "" {
			meta[basetypes.MetaDefault] = d
		}
		node := &basetypes.Node{
			ID:        gpID,
			Kind:      basetypes.KindGenericParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: line,
			StartCol:  int(decl.StartPoint().Column),
			EndLine:   line,
			EndCol:    int(decl.StartPoint().Column) + len(name),
			Language:  "typescript",
			Meta:      meta,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       gpID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		// generic constraint type reference: <T extends SomeType> where SomeType is the typed_as target
		if b := tp["bound"]; b != "" {
			for _, boundName := range langutils.GenericBoundNames(b, "") {
				canon := canonicalizeTSTypeRef(boundName)
				if canon == "" {
					continue
				}
				edgeTypedAs := &basetypes.Edge{
					From:       gpID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: canon, IsResolved: false}, pc),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       line,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(em.PrepareEdge(edgeTypedAs))
			}
		}
	}
}

func tsParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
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
	if node.ChildByFieldName("parameters") != nil {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if found := tsCallableShapeNode(child); found != nil && found.ChildByFieldName("parameters") != nil {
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
