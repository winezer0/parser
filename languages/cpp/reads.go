package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func emitCppReads(em *basetypes.NodeEmitter, root *sitter.Node, src []byte, nsMap cppNamespaceMap) {
	filePath := em.FilePath
	result := em.Result
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	tenv := buildCppLocalTypeEnvs(root, src, funcRanges)
	typeIndex := buildCppTypeIndex(result, nsMap)
	methodIndex := buildCppMethodIndex(result)
	fieldIndex := buildCppFieldIndex(result)
	walkCppFieldExpressions(root, func(node *sitter.Node) {
		if !cppIsReadableMemberAccess(node) {
			return
		}
		callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
		if callerID == "" {
			return
		}
		fieldName := cppFieldExpressionFieldName(node, src)
		if fieldName == "" {
			return
		}
		receiverNode := cppFieldExpressionReceiverNode(node)
		receiverType := resolveCppValueTypeFromNode(receiverNode, src, callerID, tenv, typeIndex, methodIndex)
		if receiverType == "" {
			return
		}
		field := fieldIndex[receiverType+"::"+fieldName]
		if field.id == "" {
			return
		}
		edge := basetypes.MakeEdge(
			basetypes.NodeString(callerID),
			basetypes.ToNode{ID: field.id, IsResolved: true},
			basetypes.EdgeReads,
			filePath,
			int(node.StartPoint().Row)+1,
		)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		result.Edges = append(result.Edges, edge)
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
			return false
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
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child != nil && child.Type() == "field_identifier" {
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}
