package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyFunctionShape 发射 Python 函数签名结构化边
func (h *PyHandler) emitPyFunctionShape(ownerID string, funcNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, declLine int) {
	if funcNode == nil {
		return
	}
	if params := funcNode.ChildByFieldName("parameters"); params != nil {
		h.emitPyParamNodes(ownerID, params, src, em, declLine)
	}
	if rt := pyReturnTypeRaw(funcNode, src); rt != "" {
		h.emitPyReturnEdges(ownerID, rt, declLine, em)
	}
	h.emitPyGenericParamNodes(ownerID, funcNode, src, em, declLine)
}

// emitPyParamNodes 发射 Python 参数节点
func (h *PyHandler) emitPyParamNodes(ownerID string, paramList *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	if paramList == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		param := paramList.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name == "" || name == "self" || name == "cls" || name == "_" {
			continue
		}
		meta := map[string]any{basetypes.MetaPosition: pos}
		// variadic 标记：*args / **kwargs
		if name == "*args" || name == "**kwargs" {
			meta[basetypes.MetaVariadic] = true
		}
		// type meta：参数类型文本
		if typeText := extractPyParamTypeText(param, src); typeText != "" {
			meta[basetypes.MetaType] = canonicalizePyTypeRef(typeText)
		}
		node := &basetypes.Node{
			Kind: basetypes.KindParam, Name: name,
			FilePath: filePath, StartLine: line, EndLine: line,
			StartCol: int(param.StartPoint().Column),
			Language: basetypes.LanguagePython, Meta: meta,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From: node.ID, To: ownerID, Kind: basetypes.EdgeParamOf,
			SourceFile: filePath, Line: line,
		}
		result.AddEdge(em.PrepareEdge(edge))
		h.emitPyParamTypeEdge(node.ID, param, src, em, line)
		pos++
	}
}

// extractPyParamTypeText 提取参数的类型注解文本
func extractPyParamTypeText(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	switch param.Type() {
	case "typed_parameter", "typed_default_parameter":
		// 尝试 NamedChild 查找 type 子节点
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				return child.Content(src)
			}
		}
		// 回退：遍历所有子节点
		for i := 0; i < int(param.ChildCount()); i++ {
			child := param.Child(i)
			if child != nil && child.Type() == "type" {
				return child.Content(src)
			}
		}
	}
	return ""
}

// extractPyParamName 提取参数名
func extractPyParamName(param *sitter.Node, src []byte) string {
	if param == nil {
		return ""
	}
	switch param.Type() {
	case "identifier":
		return param.Content(src)
	case "typed_parameter", "default_parameter", "typed_default_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "identifier" {
				return child.Content(src)
			}
		}
	case "list_splat_pattern":
		return "*args"
	case "dictionary_splat_pattern":
		return "**kwargs"
	}
	return ""
}

// emitPyParamTypeEdge 发射参数类型边
// 当参数有类型注解时发射 typed_as 边指向该类型；
// 当参数无类型注解时（如 identifier/default_parameter/list_splat_pattern 等），
// 使用 TypeNameAny 作为兜底，确保每个参数都有类型边
func (h *PyHandler) emitPyParamTypeEdge(paramID string, param *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	if param == nil {
		return
	}
	var typeNode *sitter.Node
	switch param.Type() {
	case "typed_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				typeNode = child
				break
			}
		}
	case "typed_default_parameter":
		for i := 0; i < int(param.NamedChildCount()); i++ {
			child := param.NamedChild(i)
			if child != nil && child.Type() == "type" {
				typeNode = child
				break
			}
		}
	}
	var typeName string
	if typeNode != nil {
		typeName = normalizePyTypeName(typeNode.Content(src))
	}
	if typeName == "" {
		// 无类型注解或无法解析 → 兜底为 TypeNameAny
		typeName = basetypes.TypeNameAny
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindType, Name: typeName,
		Language: basetypes.LanguagePython, IsResolved: false,
	}
	edge := basetypes.MakeEdge(paramID, toNode, basetypes.EdgeTypedAs, filePath, line)
	edge.Source = basetypes.SourceUnknown
	edge.Origin = basetypes.OriginASTInferred
	result.AddEdge(em.PrepareEdge(edge))
}

// pyReturnTypeRaw 获取 Python 函数的原始返回类型文本
func pyReturnTypeRaw(funcNode *sitter.Node, src []byte) string {
	if funcNode == nil {
		return ""
	}
	for i := 0; i < int(funcNode.NamedChildCount()); i++ {
		child := funcNode.NamedChild(i)
		if child != nil && child.Type() == "type" {
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}

// emitPyReturnEdges 发射返回值边，支持 PEP-604 联合类型拆分
func (h *PyHandler) emitPyReturnEdges(ownerID, returnType string, line int, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	types := pyResolveUnionType(returnType)
	if len(types) == 0 {
		// 回退：单类型处理
		rt := canonicalizePyTypeRef(returnType)
		if rt == "" {
			return
		}
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: rt,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeReturns, filePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		result.AddEdge(em.PrepareEdge(edge))
		return
	}
	for i, t := range types {
		rt := canonicalizePyTypeRef(t)
		if rt == "" {
			continue
		}
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: rt,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeReturns, filePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{basetypes.MetaPosition: i}
		result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitPyGenericParamNodes 发射泛型参数节点（PEP-695）
func (h *PyHandler) emitPyGenericParamNodes(ownerID string, funcNode *sitter.Node, src []byte, em *basetypes.NodeEmitter, line int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	if funcNode == nil {
		return
	}
	typeParams := funcNode.ChildByFieldName("type_parameters")
	if typeParams == nil {
		return
	}
	for i := 0; i < int(typeParams.NamedChildCount()); i++ {
		param := typeParams.NamedChild(i)
		if param == nil || param.Type() != "type_parameter" {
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
		tn := basetypes.ToNode{NodeKind: basetypes.KindGenericParam, FilePath: filePath, TypeName: "", Name: name, IsResolved: true}
		tn.StartLine = line
		gpID := basetypes.ToNodeIDWithContext(tn, pc)
		node := &basetypes.Node{
			ID: gpID, Kind: basetypes.KindGenericParam, Name: name,
			FilePath: filePath, StartLine: line, EndLine: line,
			Language: basetypes.LanguagePython,
		}
		result.AddNode(node)
		edge := &basetypes.Edge{
			From: gpID, To: ownerID, Kind: basetypes.EdgeMemberOf,
			SourceFile: filePath, Line: line, Origin: basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		// typed_as 边：Python 泛型参数无显式约束语法（PEP-695 仅声明名称），
		// 统一兜底为 TypeNameAny，保证每个泛型参数都有类型边
		toNodeGP := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: basetypes.TypeNameAny,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edgeGP := basetypes.MakeEdge(gpID, toNodeGP, basetypes.EdgeTypedAs, filePath, line)
		edgeGP.Source = basetypes.SourceUnknown
		edgeGP.Origin = basetypes.OriginASTInferred
		result.AddEdge(edgeGP)
	}
}
