package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
func (h *JSHandler) jsEmitFieldReads(filePath string, result *basetypes.ExtractionResult, exprs []jsDeferredPropExpr, funcRanges []langutils.FuncRange, tenv map[string]string, pc *basetypes.ParserContext) {
	for _, expr := range exprs {
		if expr.isWrite {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := tenv[expr.objName]
		recv := expr.objName
		if receiverType != "" {
			recv = receiverType
		}
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeReads, SourceFile: filePath, Line: expr.line,
			From: callerID,
			To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, pc),
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(edge)
	}
}

// jsEmitFieldWrites emits write edges from a deferred property expression (write context)
func (h *JSHandler) jsEmitFieldWrites(filePath string, result *basetypes.ExtractionResult, exprs []jsDeferredPropExpr, funcRanges []langutils.FuncRange, tenv map[string]string, pc *basetypes.ParserContext) {
	for _, expr := range exprs {
		if !expr.isWrite {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, expr.line)
		if callerID == "" {
			continue
		}
		receiverType := tenv[expr.objName]
		recv := expr.objName
		if receiverType != "" {
			recv = receiverType
		}
		edge := &basetypes.Edge{
			Kind: basetypes.EdgeWrites, SourceFile: filePath, Line: expr.line,
			From: callerID,
			To:   basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindField, Name: expr.name, TypeName: recv, IsResolved: false}, pc),
		}
		if receiverType != "" {
			edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		}
		result.AddEdge(edge)
	}
}
