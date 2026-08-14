package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitCppWrites(em *tsemitter.NodeEmitter, src []byte, nsMap cppNamespaceMap, funcRanges *funcRange, localTypeEnvs map[string]cppTypeEnv) {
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
		receiverType := resolveCppValueTypeFromNode(receiverNode, src, callerID, localTypeEnvs, typeIndex, methodIndex)
		if receiverType == "" {
			return
		}
		field := fieldIndex[receiverType+"::"+fieldName]
		if field.id == "" {
			return
		}

		toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeWrites, filePath, int(node.StartPoint().Row)+1)
		edge.Meta = map[string]any{basetypes.MetaReceiverType: receiverType}
		result.AddEdge(em.PrepareEdge(edge))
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
	id        string
	fieldType string
}

func (h *CppHandler) buildCppFieldIndex(result *basetypes.ExtractionResult) map[string]cppFieldInfo {
	index := make(map[string]cppFieldInfo)
	nodes := result.Nodes
	if result != nil && result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.FieldNodes
	}
	for _, node := range nodes {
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
