package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cEmitFieldReads emits a read edge from a deferred field expression (read context)
func (h *CHandler) cEmitFieldReads(filePath string, result *basetypes.ExtractionResult, exprs []cDeferredFieldExpr, funcRanges []funcRange, tenv map[string]map[string]string, pc *basetypes.ParserContext) {
	for _, expr := range exprs {
		if expr.isWrite {
			continue
		}
		callerID := findEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := h.cResolveReceiver(expr.argName, callerID, tenv)
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: expr.line,
			From: callerID,
		}
		if resolvedID := h.cResolveFieldID(filePath, receiverType, expr.name, result); resolvedID != "" {
			edge.To = resolvedID
		} else {
			toNode := basetypes.ToNode{Name: receiverType + "." + expr.name, Language: "c", NodeKind: basetypes.KindField, IsResolved: false}
			edge.To = basetypes.ToNodeIDWithContext(toNode, pc)
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(edge)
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
