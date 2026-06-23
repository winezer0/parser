package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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

func phpEmitFieldReads(filePath string, result *basetypes.ExtractionResult, propExprs []phpDeferredPropExpr, tenv map[string]string) {
	funcRanges := langutils.BuildFuncRanges(result)
	for _, expr := range propExprs {
		if expr.isWrite {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := tenv[expr.objName]
		toTarget := string(basetypes.MakeToNodeUNRESOLVED(expr.objName + "." + expr.name).ToNodeID())
		if receiverType != "" {
			toTarget = string(basetypes.MakeToNodeUNRESOLVED(receiverType + "." + expr.name).ToNodeID())
		}
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: expr.line,
			From: basetypes.NodeString(callerID),
			To:   basetypes.NodeString(toTarget),
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.Edges = append(result.Edges, edge)
	}
}

func phpEmitFieldWrites(filePath string, result *basetypes.ExtractionResult, propExprs []phpDeferredPropExpr, tenv map[string]string) {
	funcRanges := langutils.BuildFuncRanges(result)
	for _, expr := range propExprs {
		if !expr.isWrite {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := tenv[expr.objName]
		toTarget := string(basetypes.MakeToNodeUNRESOLVED(expr.objName + "." + expr.name).ToNodeID())
		if receiverType != "" {
			toTarget = string(basetypes.MakeToNodeUNRESOLVED(receiverType + "." + expr.name).ToNodeID())
		}
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: expr.line,
			From: basetypes.NodeString(callerID),
			To:   basetypes.NodeString(toTarget),
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.Edges = append(result.Edges, edge)
	}
}
