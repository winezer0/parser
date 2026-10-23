package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitCppReads(em *tsemitter.NodeEmitter, src []byte, funcRanges *funcRange, declarations *cppDeclarationContext) {
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	if funcRanges == nil {
		funcRanges = buildFuncRanges(result)
	}
	fieldIndex := h.buildCppFieldIndex(result)
	owners := buildCppFunctionBodies(root, em.Result)
	walkCppFieldExpressions(root, func(node *sitter.Node) {
		if !cppIsReadableMemberAccess(node) {
			return
		}
		callerID := cppFactOwnerIDAt(node, owners, result)
		if callerID == "" {
			return
		}
		fieldName := cppFieldExpressionFieldName(node, src)
		if fieldName == "" {
			return
		}
		receiverNode := cppFieldExpressionReceiverNode(node)
		receiverType := declarations.valueType(receiverNode, 0)
		targetReceiver, meta := declarations.fieldEvidence(receiverNode, receiverType)
		if targetReceiver == "" {
			return
		}
		field := fieldIndex[receiverType+"::"+fieldName]
		toNode := cppFieldAccessTarget(field, targetReceiver, fieldName)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
		result.AddEdge(edge)
	})
}

func cppIsReadableMemberAccess(node *sitter.Node) bool {
	if node == nil || node.Type() != "field_expression" {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "call_expression" {
		function := parent.ChildByFieldName("function")
		if function != nil && function.Equal(node) {
			return false
		}
	}
	if parent.Type() == "assignment_expression" {
		left := parent.ChildByFieldName("left")
		if left != nil && left.Equal(node) {
			operator := parent.ChildByFieldName("operator")
			if operator == nil && parent.ChildCount() > 1 {
				operator = parent.Child(1)
			}
			return operator != nil && operator.Type() != "="
		}
	}
	return true
}

func walkCppFieldExpressions(root *sitter.Node, visit func(*sitter.Node)) {
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "field_expression" {
			visit(node)
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			walk(node.NamedChild(index))
		}
	}
	walk(root)
}

func cppFieldExpressionFieldName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if field := node.ChildByFieldName("field"); field != nil {
		return strings.TrimSpace(field.Content(src))
	}
	return ""
}
