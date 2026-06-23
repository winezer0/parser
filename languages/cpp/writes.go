package cpp

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func emitCppWrites(em *basetypes.NodeEmitter, root *sitter.Node, src []byte, nsMap cppNamespaceMap) {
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
		if !cppIsWritableMemberAccess(node) {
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
			basetypes.EdgeWrites,
			filePath,
			int(node.StartPoint().Row)+1,
		)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		result.Edges = append(result.Edges, edge)
	})
}

func cppIsWritableMemberAccess(node *sitter.Node) bool {
	if node == nil || node.Type() != "field_expression" {
		return false
	}
	parent := node.Parent()
	if parent == nil || parent.Type() != "assignment_expression" {
		return false
	}
	left := parent.ChildByFieldName("left")
	return left != nil && left.Equal(node)
}

type cppFieldInfo struct {
	id        basetypes.NodeString
	fieldType string
}

func buildCppFieldIndex(result *basetypes.ExtractionResult) map[string]cppFieldInfo {
	index := make(map[string]cppFieldInfo)
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" {
			continue
		}
		fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
		key := receiver + "::" + node.Name
		if _, exists := index[key]; !exists {
			index[key] = cppFieldInfo{id: node.ID, fieldType: fieldType}
		}
	}
	return index
}
