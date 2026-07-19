package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitTSFunctionShapeSubGraph 发射 TypeScript 函数签名的子图节点和边：
//   - KindGenericParam 节点 + EdgeMemberOf（泛型参数）
//   - KindParam 节点 + EdgeParamOf + EdgeTypedAs（形参）
//   - EdgeReturns（返回值类型）
//
// 保持 emitTSFunctionShape（元数据填充）独立运行，互不干扰
func (h *TSHandler) emitTSFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if declNode == nil {
		return
	}
	// 定位到实际的函数形体节点（含 parameters）
	callable := tsCallableNode(declNode)
	if callable == nil {
		return
	}
	if params := tsParamsList(callable); params != nil {
		h.emitTSParamNodes(ownerID, params, src, filePath, declLine, result, pc)
	}
	if rt := tsReturnTypeRaw(callable, src); rt != "" {
		h.emitTSReturnEdges(ownerID, rt, filePath, declLine, result, pc)
	}
	h.emitTSGenericParamNodes(ownerID, callable, src, filePath, declLine, result, pc)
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

// emitTSParamNodes 遍历形参列表，为每个参数发射 KindParam 节点 + EdgeParamOf + EdgeTypedAs
func (h *TSHandler) emitTSParamNodes(ownerID string, params *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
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
		basetypes.ApplyParserContextToNode(node, pc)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		basetypes.ApplyParserContextToEdge(edge, pc)
		result.AddEdge(edge)
		// 无类型注解时用 TypeNameAny 兜底，以便下游 resolver 触发类型推断
		typedTarget := basetypes.TypeNameAny
		if canon := canonicalizeTSTypeRef(typeName); canon != "" {
			typedTarget = canon
		}
		edgeTypedAs := &basetypes.Edge{
			From:       paramID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typedTarget, IsResolved: false}, pc),
			Kind:       basetypes.EdgeTypedAs,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTInferred,
		}
		basetypes.ApplyParserContextToEdge(edgeTypedAs, pc)
		result.AddEdge(edgeTypedAs)
		pos++
	}
}

// emitTSReturnEdges 解析返回类型注解，为每个顶层类型发射 EdgeReturns
func (h *TSHandler) emitTSReturnEdges(ownerID, returnText, filePath string, line int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if returnText == "" {
		return
	}
	// ponytail: 移除 isTSPrimitive 过滤，所有类型均发射 returns 边
	for i, raw := range splitTSUnionType(returnText) {
		t := canonicalizeTSTypeRef(raw)
		if t == "" {
			continue
		}
		edgeReturns := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: t, IsResolved: false}, pc),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaPosition: i,
			},
		}
		basetypes.ApplyParserContextToEdge(edgeReturns, pc)
		result.AddEdge(edgeReturns)
	}
}

// emitTSGenericParamNodes 发射泛型参数节点（KindGenericParam）+ EdgeMemberOf + EdgeTypedAs
func (h *TSHandler) emitTSGenericParamNodes(ownerID string, decl *sitter.Node, src []byte, filePath string, line int, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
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
		basetypes.ApplyParserContextToNode(node, pc)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       gpID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTResolved,
		}
		basetypes.ApplyParserContextToEdge(edge, pc)
		result.AddEdge(edge)
		// 泛型约束类型引用：<T extends SomeType> 中 SomeType 作为 typed_as 目标
		if b := tp["bound"]; b != "" {
			if canon := canonicalizeTSTypeRef(b); canon != "" {
				edgeTypedAs := &basetypes.Edge{
					From:       gpID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: canon, IsResolved: false}, pc),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       line,
					Origin:     basetypes.OriginASTInferred,
				}
				basetypes.ApplyParserContextToEdge(edgeTypedAs, pc)
				result.AddEdge(edgeTypedAs)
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
