package java

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJavaReads walks the AST for field_access nodes and emits EdgeReads
func (h *JavaHandler) emitJavaReads(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, tenv typeEnv, em *tsemitter.NodeEmitter) {
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	fieldIndex := h.buildJavaFieldIndex(result)
	walkJavaFieldAccesses(root, func(node *sitter.Node) {
		if isJavaFieldAccessWritable(node) {
			return
		}
		h.emitJavaReadWriteEdge(node, src, filePath, result, tenv, funcRanges, fieldIndex, basetypes.EdgeReads, em)
	})
}

// emitJavaWrites walks the AST for field_access nodes and emits EdgeWrites
func (h *JavaHandler) emitJavaWrites(root *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, tenv typeEnv, em *tsemitter.NodeEmitter) {
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	fieldIndex := h.buildJavaFieldIndex(result)
	walkJavaFieldAccesses(root, func(node *sitter.Node) {
		if !isJavaFieldAccessWritable(node) {
			return
		}
		h.emitJavaReadWriteEdge(node, src, filePath, result, tenv, funcRanges, fieldIndex, basetypes.EdgeWrites, em)
	})
}

// walkJavaFieldAccesses recursively visits all field_access nodes in the AST
func walkJavaFieldAccesses(node *sitter.Node, visit func(*sitter.Node)) {
	if node == nil {
		return
	}
	if node.Type() == "field_access" {
		visit(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJavaFieldAccesses(node.NamedChild(i), visit)
	}
}

// isJavaFieldAccessWritable returns true if field_access is on assignment left side or update expression
func isJavaFieldAccessWritable(node *sitter.Node) bool {
	if node == nil || node.Type() != "field_access" {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return false
	}
	if parent.Type() == "assignment_expression" {
		if left := parent.ChildByFieldName("left"); left != nil && left.Id() == node.Id() {
			return true
		}
	}
	if parent.Type() == "update_expression" {
		return true
	}
	return false
}

// emitJavaReadWriteEdge resolves field access and emits a read or write edge
func (h *JavaHandler) emitJavaReadWriteEdge(node *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult, tenv typeEnv, funcRanges *funcRange, fieldIndex map[string]string, kind basetypes.EdgeKind, em *tsemitter.NodeEmitter) {
	callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
	if callerID == "" {
		return
	}
	fieldNode := node.ChildByFieldName("field")
	if fieldNode == nil {
		return
	}
	fieldName := strings.TrimSpace(fieldNode.Content(src))
	if fieldName == "" {
		return
	}
	recvType := h.resolveJavaFieldAccessReceiver(node, src, tenv, result, callerID)
	if recvType == "" {
		return
	}
	fieldKey := recvType + "::" + fieldName
	fieldID, ok := fieldIndex[fieldKey]
	if !ok {
		return
	}
	toNode := basetypes.ToNode{ID: fieldID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: kind, Line: int(node.StartPoint().Row) + 1, Meta: map[string]any{basetypes.MetaReceiverType: recvType}})
	result.AddEdge(edge)
}

// resolveJavaFieldAccessReceiver extracts object text from field_access and resolves receiver type
func (h *JavaHandler) resolveJavaFieldAccessReceiver(node *sitter.Node, src []byte, tenv typeEnv, result *basetypes.ExtractionResult, callerID string) string {
	if node == nil {
		return ""
	}
	objNode := node.ChildByFieldName("object")
	if objNode == nil {
		return ""
	}
	objText := strings.TrimSpace(objNode.Content(src))
	if objText == "" {
		return ""
	}
	return h.resolveJavaFieldReceiver(objText, tenv, result, callerID)
}
