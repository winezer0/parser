package java

import (
	"github.com/winezer0/parser/basetypes"
)

// buildJavaFieldIndex 构建 className::fieldName → fieldNodeID 的索引
func buildJavaFieldIndex(result *basetypes.ExtractionResult) map[string]basetypes.NodeString {
	index := make(map[string]basetypes.NodeString)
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
func resolveJavaFieldReceiver(receiver string, tenv typeEnv, result *basetypes.ExtractionResult, callerID string) string {
	if receiver == "this" {
		for _, n := range result.Nodes {
			if string(n.ID) == callerID {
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
func emitJavaFieldEdges(accesses []javaDeferredFieldAccess, funcRanges []funcRange, result *basetypes.ExtractionResult, tenv typeEnv, filePath string) {
	if len(accesses) == 0 {
		return
	}
	fieldIndex := buildJavaFieldIndex(result)
	for _, fa := range accesses {
		callerID := findEnclosingFunc(funcRanges, fa.line)
		if callerID == "" {
			continue
		}
		recvType := resolveJavaFieldReceiver(fa.receiver, tenv, result, callerID)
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
		edge := basetypes.MakeEdge(basetypes.NodeString(callerID), toNode, kind, filePath, fa.line)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: recvType}
		result.Edges = append(result.Edges, edge)
	}
}
