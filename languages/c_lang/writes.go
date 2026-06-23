package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// cEmitFieldWrites 从延迟的字段表达式（写入上下文）中发射写边
func cEmitFieldWrites(filePath string, result *basetypes.ExtractionResult, exprs []cDeferredFieldExpr, funcRanges []funcRange, tenv map[string]map[string]string) {
	for _, expr := range exprs {
		if !expr.isWrite {
			continue
		}
		callerID := findEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := cResolveReceiver(expr.argName, callerID, tenv)
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: expr.line,
			From: basetypes.NodeString(callerID),
		}
		if resolvedID := cResolveFieldID(filePath, receiverType, expr.name, result); resolvedID != "" {
			edge.To = basetypes.NodeString(resolvedID)
		} else {
			toNode := langutils.BuildSymbolToNode(receiverType+"."+expr.name, "c", basetypes.KindField)
			edge.To = basetypes.NodeString(toNode.ToString())
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.Edges = append(result.Edges, edge)
	}
}

// cResolveReceiver 从局部变量推断接收者类型，归一化后返回
func cResolveReceiver(varName, callerID string, tenv map[string]map[string]string) string {
	if tenv == nil {
		return ""
	}
	scope, ok := tenv[callerID]
	if !ok {
		return ""
	}
	return cNormalizeTypeName(scope[varName])
}

// cResolveFieldID 通过字段名和接收者类型查找已解析的字段节点 ID
func cResolveFieldID(filePath, receiverType, fieldName string, result *basetypes.ExtractionResult) string {
	for _, n := range result.Nodes {
		if n == nil || n.Kind != basetypes.KindField || n.Name != fieldName {
			continue
		}
		if n.Meta[basetypes.MetaReceiver] == receiverType {
			return string(n.ID)
		}
	}
	return ""
}

// cFieldExistsInResult 检查字段节点是否存在于结果中
func cFieldExistsInResult(fieldID string, result *basetypes.ExtractionResult) bool {
	for _, n := range result.Nodes {
		if n != nil && string(n.ID) == fieldID {
			return true
		}
	}
	return false
}
