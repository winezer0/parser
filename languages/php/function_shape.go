package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPHPFunctionShapeSubGraph emits the subgraph nodes and edges for a PHP function signature:
//   - KindParam nodes + EdgeParamOf + EdgeTypedAs (parameters)
//   - EdgeReturns (return value type)
//
// It runs independently from emitPHPFunctionShape (metadata population) without interfering with it.
func (h *PhpHandler) emitPHPFunctionShapeSubGraph(ownerID string, declNode *sitter.Node, src []byte, em *tsemitter.NodeEmitter, declLine int) {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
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
		if param == nil || !phpIsParameterNode(param) {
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
		startLine := int(param.StartPoint().Row) + 1
		if startLine == 0 {
			startLine = declLine
		}
		node := &basetypes.Node{
			Kind:      basetypes.KindParam,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   startLine,
			Language:  basetypes.LanguagePHP,
			Meta:      map[string]any{basetypes.MetaPosition: pos},
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       node.ID,
			To:         ownerID,
			Kind:       basetypes.EdgeParamOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		// Extract parameter type declarations and emit typed_as edges.
		if typeNode := param.ChildByFieldName("type"); typeNode != nil {
			typeName := strings.TrimSpace(typeNode.Content(src))
			if typeName != "" {
				edgeTypedAs := &basetypes.Edge{
					From:       node.ID,
					To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, IsResolved: false}, pc),
					Kind:       basetypes.EdgeTypedAs,
					SourceFile: filePath,
					Line:       startLine,
					Origin:     basetypes.OriginASTInferred,
				}
				result.AddEdge(em.PrepareEdge(edgeTypedAs))
			}
		}
		pos++
	}
	// Emit the return type edge.
	if ret := phpReturnType(declNode, src); ret != "" {
		line := declLine
		edge := &basetypes.Edge{
			From:       ownerID,
			To:         basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: ret, IsResolved: false}, pc),
			Kind:       basetypes.EdgeReturns,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
		}
		result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitPHPFunctionShape extracts parameter and return type metadata for PHP functions and methods.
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
		meta[basetypes.MetaParams] = params
	}
	target.ArgCount = langutils.CountFieldParameterRange(node, "parameters", src)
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
		if param == nil || !phpIsParameterNode(param) {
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
	if node == nil {
		return nil
	}
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		if nameNode.Type() == "variable_name" {
			return nameNode
		}
		if nameNode.Type() == "by_ref" {
			return phpFindNamedChild(nameNode, "variable_name")
		}
	}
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

// phpIsParameterNode reports whether a node declares a supported PHP parameter.
func phpIsParameterNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "simple_parameter", "property_promotion_parameter":
		return true
	default:
		return false
	}
}

func phpReturnType(node *sitter.Node, src []byte) string {
	returnNode := node.ChildByFieldName("return_type")
	if returnNode == nil {
		return ""
	}
	return strings.TrimSpace(returnNode.Content(src))
}
