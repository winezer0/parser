package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPHPFunctionShapeSubGraph 发射 PHP 函数签名的子图节点和边：
//   - KindParam 节点 + EdgeParamOf + EdgeTypedAs（形参）
//   - EdgeReturns（返回值类型）
//
// 与 emitPHPFunctionShape（元数据填充）独立运行，互不干扰
func (h *PhpHandler) emitPHPFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, filePath string, declLine int, result *basetypes.ExtractionResult) {
	if declNode == nil {
		return
	}
	params := declNode.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil || param.Type() != "simple_parameter" {
			continue
		}
		nameNode := findPHPParamName(param)
		if nameNode == nil {
			continue
		}
		name := strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
		if name == "" {
			continue
		}
		paramID := basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: filePath, StartLine: declLine, IsResolved: false}.ToNodeID()
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			ID:        paramID,
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   startLine,
			Language:  basetypes.LanguagePHP,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
		}
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       paramID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(edge)
		// 提取参数类型声明并发射 typed_as 边
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeName := strings.TrimSpace(typeNode.Content(src))
			if typeName != "" {
				edgeTypedAs := &basetypes.Edge{
					From:       paramID,
					To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: typeName, IsResolved: false}.ToNodeID(),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(edgeTypedAs)
			}
		}
		pos++
	}
	// 发射返回类型边
	if ret := phpReturnType(declNode, src); ret != "" {
		line := declLine
		edge := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false}.ToNodeID(),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(edge)
	}
}

// emitPHPFunctionShape 提取 PHP 函数/方法的参数与返回类型元数据。
func (h *PhpHandler) emitPHPFunctionShape(node *sitter.Node, src []byte, target *basetypes.Node) {
	if node == nil || target == nil {
		return
	}
	meta := target.Meta
	if meta == nil {
		meta = map[string]any{}
		target.Meta = meta
	}
	if params := phpParamNames(node, src); len(params) > 0 {
		meta["params"] = params
	}
	target.ArgCount = langutils.CountFieldNamedChildren(node, "parameters")
	if ret := phpReturnType(node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
}

func phpParamNames(node *sitter.Node, src []byte) []string {
	paramsNode := node.ChildByFieldName("parameters")
	if paramsNode == nil {
		return nil
	}
	params := make([]string, 0)
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil || param.Type() != "simple_parameter" {
			continue
		}
		nameNode := findPHPParamName(param)
		if nameNode == nil {
			continue
		}
		name := strings.TrimPrefix(strings.TrimSpace(nameNode.Content(src)), "$")
		if name != "" {
			params = append(params, name)
		}
	}
	return params
}

func findPHPParamName(node *sitter.Node) *sitter.Node {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "variable_name" {
			return child
		}
	}
	return nil
}

func phpReturnType(node *sitter.Node, src []byte) string {
	returnNode := node.ChildByFieldName("return_type")
	if returnNode == nil {
		return ""
	}
	return strings.TrimSpace(returnNode.Content(src))
}
