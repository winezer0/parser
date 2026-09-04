package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// cEmitFieldWrites emits write edges from a deferred field expression (write context)
func (h *CHandler) cEmitFieldWrites(filePath string, result *basetypes.ExtractionResult, exprs []cDeferredFieldExpr, funcRanges *funcRange, tenv map[string]map[string]string, em *tsemitter.NodeEmitter) {
	for _, expr := range exprs {
		if !expr.isWrite {
			continue
		}
		callerID := findEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := h.cResolveReceiver(expr.argName, callerID, tenv)
		toNode := basetypes.ToNode{}
		if resolvedID := h.cResolveFieldID(filePath, receiverType, expr.name, result); resolvedID != "" {
			toNode = basetypes.ToNodeFromID(resolvedID)
		} else {
			toNode = basetypes.ToNode{Name: receiverType + "." + expr.name, Language: "c", NodeKind: basetypes.KindField, IsResolved: false}
		}
		meta := map[string]any(nil)
		if receiverType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: expr.line, Meta: meta}))
	}
}

// cResolveReceiver infers the receiver type from local variables and returns after normalization
func (h *CHandler) cResolveReceiver(varName, callerID string, tenv map[string]map[string]string) string {
	if tenv == nil {
		return ""
	}
	scope, ok := tenv[callerID]
	if !ok {
		return ""
	}
	return cNormalizeTypeName(scope[varName])
}

// cResolveFieldID Finds the resolved field node ID by field name and receiver type
func (h *CHandler) cResolveFieldID(filePath, receiverType, fieldName string, result *basetypes.ExtractionResult) string {
	if result != nil && result.FileFactIndex != nil {
		for _, node := range result.FileFactIndex.Fields(receiverType, fieldName) {
			if node != nil && node.Kind == basetypes.KindField {
				return node.ID
			}
		}
		return ""
	}
	for _, n := range result.Nodes {
		if n == nil || n.Kind != basetypes.KindField || n.Name != fieldName {
			continue
		}
		if n.Meta[basetypes.MetaReceiver] == receiverType {
			return n.ID
		}
	}
	return ""
}

// cFieldExistsInResult checks whether the field node exists in the result
func (h *CHandler) cFieldExistsInResult(fieldID string, result *basetypes.ExtractionResult) bool {
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Node(fieldID) != nil
	}
	for _, n := range result.Nodes {
		if n != nil && n.ID == fieldID {
			return true
		}
	}
	return false
}
