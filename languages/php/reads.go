package php

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpDeferredPropExpr struct {
	name    string
	objName string
	line    int
	isWrite bool
}

func phpIsPropExprWrite(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil || parent.Type() != "assignment_expression" {
		return false
	}
	left := parent.ChildByFieldName("left")
	if left == nil {
		return false
	}
	return node.Equal(left)
}

func phpCapturePropExpr(node *sitter.Node, src []byte) phpDeferredPropExpr {
	objName := ""
	if objNode := node.ChildByFieldName("object"); objNode != nil {
		objName = objNode.Content(src)
	}
	name := ""
	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		name = nameNode.Content(src)
	}
	return phpDeferredPropExpr{
		name:    name,
		objName: objName,
		line:    int(node.StartPoint().Row) + 1,
		isWrite: phpIsPropExprWrite(node),
	}
}

func (h *PhpHandler) phpEmitFieldReads(filePath string, result *basetypes.ExtractionResult, propExprs []phpDeferredPropExpr, tenv *phpTypeEnv, pc *basetypes.ParserContext, closureBodies map[string]*sitter.Node) {
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	for _, expr := range propExprs {
		if expr.isWrite {
			continue
		}
		callerID := phpClosureOwnerForLine(closureBodies, expr.line)
		if callerID == "" {
			callerID = funcRangeIndex.FindEnclosingFunc(expr.line)
		}
		if callerID == "" {
			continue
		}
		receiverType := tenv.lookup(expr.objName, expr.line)
		recv := expr.objName
		if receiverType != "" {
			recv = receiverType
		}
		toTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, pc)
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: expr.line,
			From: callerID,
			To:   toTarget,
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(edge)
	}
}

func (h *PhpHandler) phpEmitFieldWrites(filePath string, result *basetypes.ExtractionResult, propExprs []phpDeferredPropExpr, tenv *phpTypeEnv, pc *basetypes.ParserContext, closureBodies map[string]*sitter.Node) {
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	for _, expr := range propExprs {
		if !expr.isWrite {
			continue
		}
		callerID := phpClosureOwnerForLine(closureBodies, expr.line)
		if callerID == "" {
			callerID = funcRangeIndex.FindEnclosingFunc(expr.line)
		}
		if callerID == "" {
			continue
		}
		receiverType := tenv.lookup(expr.objName, expr.line)
		recv := expr.objName
		if receiverType != "" {
			recv = receiverType
		}
		toTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, pc)
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: expr.line,
			From: callerID,
			To:   toTarget,
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(edge)
	}
}

func phpClosureOwnerForLine(closureBodies map[string]*sitter.Node, line int) string {
	ownerID := ""
	bestSpan := int(^uint(0) >> 1)
	for id, closure := range closureBodies {
		if closure == nil {
			continue
		}
		start := int(closure.StartPoint().Row) + 1
		end := int(closure.EndPoint().Row) + 1
		if line < start || line > end || end-start >= bestSpan {
			continue
		}
		ownerID = id
		bestSpan = end - start
	}
	return ownerID
}
