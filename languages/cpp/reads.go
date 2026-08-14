package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitCppReads(em *tsemitter.NodeEmitter, src []byte, nsMap cppNamespaceMap, funcRanges *funcRange, localTypeEnvs map[string]cppTypeEnv) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	if funcRanges == nil {
		funcRanges = buildFuncRanges(result)
	}
	if localTypeEnvs == nil {
		localTypeEnvs = buildCppLocalTypeEnvs(root, src, funcRanges)
	}
	typeIndex := h.buildCppTypeIndex(result, nsMap)
	methodIndex := h.buildCppMethodIndex(result)
	fieldIndex := h.buildCppFieldIndex(result)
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
		receiverType := resolveCppValueTypeFromNode(receiverNode, src, callerID, localTypeEnvs, typeIndex, methodIndex)
		if receiverType == "" {
			return
		}
		field := fieldIndex[receiverType+"::"+fieldName]
		if field.id == "" {
			return
		}

		toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeReads, filePath, int(node.StartPoint().Row)+1)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		result.AddEdge(em.PrepareEdge(edge))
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
