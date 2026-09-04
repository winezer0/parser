package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// buildJavaFieldIndex builds an index of className::fieldName → fieldNodeID
func (h *JavaHandler) buildJavaFieldIndex(result *basetypes.ExtractionResult) map[string]string {
	index := make(map[string]string)
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, n := range nodes {
				if n == nil || n.Kind != basetypes.KindField {
					continue
				}
				receiver := nodeReceiverName(n)
				if receiver != "" && n.Name != "" {
					index[receiver+"::"+n.Name] = n.ID
				}
			}
		}
		return index
	}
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

// resolveJavaFieldReceiver resolves the receiver type for field access
func (h *JavaHandler) resolveJavaFieldReceiver(receiver string, tenv typeEnv, result *basetypes.ExtractionResult, callerID string) string {
	if receiver == "this" {
		if result != nil && result.FileFactIndex != nil {
			return result.FileFactIndex.Receiver(callerID)
		}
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

// emitJavaFieldEdges processes all field access events and emits reads/writes edges
func (h *JavaHandler) emitJavaFieldEdges(accesses []javaDeferredFieldAccess, funcRanges *funcRange, result *basetypes.ExtractionResult, tenv typeEnv, filePath string) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageJava, result)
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
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: kind, Line: fa.line, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
		result.AddEdge(edge)
	}
}
