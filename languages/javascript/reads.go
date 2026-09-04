package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// jsDeferredPropExpr deferred processing property expression
type jsDeferredPropExpr struct {
	name    string
	objName string
	line    int
	isWrite bool
}

// jsIsPropExprWrite determines whether the property expression is a write context (left side of the assignment statement)
func jsIsPropExprWrite(node *sitter.Node) bool {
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

// jsEmitFieldReads emits a read edge from a deferred property expression (read context)
func (h *JSHandler) jsEmitFieldReads(filePath string, result *basetypes.ExtractionResult, exprs []jsDeferredPropExpr, funcRangeIndex *basetypes.FuncRangeIndex, tenv map[string]string, em *tsemitter.NodeEmitter) {
	for _, expr := range exprs {
		if expr.isWrite {
			continue
		}
		callerID := funcRangeIndex.FindEnclosingFunc(expr.line)
		if callerID == "" {
			continue
		}
		receiverType := tenv[expr.objName]
		recv := expr.objName
		if receiverType != "" {
			recv = receiverType
		}
		meta := map[string]any(nil)
		if receiverType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, Kind: basetypes.EdgeReads, SourceFile: filePath, Line: expr.line, Meta: meta}))
	}
}

// jsEmitFieldWrites emits write edges from a deferred property expression (write context)
func (h *JSHandler) jsEmitFieldWrites(filePath string, result *basetypes.ExtractionResult, exprs []jsDeferredPropExpr, funcRangeIndex *basetypes.FuncRangeIndex, tenv map[string]string, em *tsemitter.NodeEmitter) {
	for _, expr := range exprs {
		if !expr.isWrite {
			continue
		}
		callerID := funcRangeIndex.FindEnclosingFunc(expr.line)
		if callerID == "" {
			continue
		}
		receiverType := tenv[expr.objName]
		recv := expr.objName
		if receiverType != "" {
			recv = receiverType
		}
		meta := map[string]any(nil)
		if receiverType != "" {
			meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: expr.line, Meta: meta}))
	}
}
