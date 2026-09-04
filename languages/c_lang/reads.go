package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cEmitFieldReads emits a read edge from a deferred field expression (read context)
func (h *CHandler) cEmitFieldReads(filePath string, result *basetypes.ExtractionResult, exprs []cDeferredFieldExpr, funcRanges *funcRange, tenv map[string]map[string]string, em *tsemitter.NodeEmitter) {
	for _, expr := range exprs {
		if expr.isWrite {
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
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, SourceFile: filePath, Line: expr.line, Meta: meta}))
	}
}

// cIsFieldExprWrite determines whether the field expression is a write context (left side of the assignment statement)
func cIsFieldExprWrite(node *sitter.Node) bool {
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
