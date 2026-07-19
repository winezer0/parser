package java

import (
	"github.com/winezer0/parser/basetypes"
)

// buildJavaFieldIndex 构建 className::fieldName → fieldNodeID 的索引
func (h *JavaHandler) buildJavaFieldIndex(result *basetypes.ExtractionResult) map[string]string {
	index := make(map[string]string)
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := n.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || n.Name == "" {
			continue
		}
		index[receiver+"::"+n.Name] = n.ID
	}
	return index
}

// resolveJavaFieldReceiver 解析字段访问的接收者类型
func (h *JavaHandler) resolveJavaFieldReceiver(receiver string, tenv typeEnv, result *basetypes.ExtractionResult, callerID string) string {
	if receiver == "this" {
		for _, n := range result.Nodes {
			if n.ID == callerID {
				if r, ok := n.Meta[basetypes.MetaReceiver].(string); ok && r != "" {
					return r
				}
				break
			}
		}
		return ""
	}
	if t, ok := tenv[receiver]; ok {
		return normalizeJavaTypeName(t)
	}
	return ""
}

// emitJavaFieldEdges 处理所有字段访问事件，发射 reads/writes 边
func (h *JavaHandler) emitJavaFieldEdges(accesses []javaDeferredFieldAccess, funcRanges []funcRange, result *basetypes.ExtractionResult, tenv typeEnv, filePath string) {
	if len(accesses) == 0 {
		return
	}
	fieldIndex := h.buildJavaFieldIndex(result)
	for _, fa := range accesses {
		callerID := findEnclosingFunc(funcRanges, fa.line)
		if callerID == "" {
			continue
		}
		recvType := h.resolveJavaFieldReceiver(fa.receiver, tenv, result, callerID)
		if recvType == "" {
			continue
		}
		fieldKey := recvType + "::" + fa.field
		fieldID, ok := fieldIndex[fieldKey]
		if !ok {
			continue
		}
		toNode := basetypes.ToNode{ID: fieldID, IsResolved: true}
		kind := basetypes.EdgeReads
		if fa.isWrite() {
			kind = basetypes.EdgeWrites
		}
		edge := basetypes.MakeEdge(callerID, toNode, kind, filePath, fa.line)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		result.AddEdge(edge)
	}
}
