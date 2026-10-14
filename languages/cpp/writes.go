package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitCppWrites(em *tsemitter.NodeEmitter, src []byte, nsMap cppNamespaceMap, funcRanges *funcRange, localTypeEnvs map[string]cppTypeEnv) {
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
	owners := functions.BuildFunctionBodyIndex(root, funcRanges, "function_definition")
	walkCppFieldExpressions(root, func(node *sitter.Node) {
		if !cppIsWritableMemberAccess(node) {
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
		receiverType := cppStructuralReceiverType(receiverNode, cppStructuralReceiverContext{src, cppOwnerIDAt(node, owners), localTypeEnvs, typeIndex, methodIndex, fieldIndex})
		targetReceiver, meta := cppFieldReceiverEvidence(receiverNode, src, receiverType)
		if targetReceiver == "" {
			return
		}
		field := fieldIndex[receiverType+"::"+fieldName]
		toNode := cppFieldAccessTarget(field, targetReceiver, fieldName)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, SourceNode: node, Meta: meta})
		result.AddEdge(edge)
	})
}

// cppFieldAccessTarget retains an unresolved access when the receiver type has no declared field.
func cppFieldAccessTarget(field cppFieldInfo, receiverType, name string) basetypes.ToNode {
	if field.id != "" {
		return basetypes.ToNode{ID: field.id, IsResolved: true}
	}
	return basetypes.ToNode{NodeKind: basetypes.KindField, Name: name, TypeName: receiverType, Language: basetypes.LanguageCpp, IsResolved: false}
}

// cppFieldReceiverEvidence preserves the raw receiver only when no type is proven.
func cppFieldReceiverEvidence(node *sitter.Node, src []byte, receiverType string) (string, map[string]any) {
	if receiverType != "" {
		return receiverType, map[string]any{basetypes.MetaReceiverType: receiverType}
	}
	if node == nil {
		return "", nil
	}
	if node.Type() == "identifier" {
		if _, scoped := cppDeclaredValueTypeAt(node, src, node.Content(src)); scoped {
			return strings.TrimSpace(node.Content(src)), map[string]any{basetypes.MetaReceiverEvidence: basetypes.ReceiverEvidenceNone}
		}
	}
	return strings.TrimSpace(node.Content(src)), nil
}

func cppIsWritableMemberAccess(node *sitter.Node) bool {
	if node == nil || node.Type() != "field_expression" {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return false
	}
	switch parent.Type() {
	case "assignment_expression":
		left := parent.ChildByFieldName("left")
		return left != nil && left.Equal(node)
	case "update_expression":
		argument := parent.ChildByFieldName("argument")
		return argument != nil && argument.Equal(node)
	}
	return false
}

type cppFieldInfo struct {
	id        string
	fieldType string
}

func (h *CppHandler) buildCppFieldIndex(result *basetypes.ExtractionResult) map[string]cppFieldInfo {
	index := make(map[string]cppFieldInfo)
	nodes := result.Nodes
	if result != nil && result.FileFactIndex != nil {
		nodes = result.FileFactIndex.FieldsAll()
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
		info := cppFieldInfo{id: node.ID, fieldType: fieldType}
		for _, key := range cppFieldIndexKeys(node.PkgName, receiver, node.Name) {
			if _, exists := index[key]; !exists {
				index[key] = info
			}
		}
	}
	return index
}

// cppFieldIndexKeys returns unqualified and namespace-qualified field lookup keys.
func cppFieldIndexKeys(pkgName, receiver, fieldName string) []string {
	key := receiver + "::" + fieldName
	keys := []string{key}
	if pkgName == "" || strings.Contains(receiver, "::") {
		return keys
	}
	qualified := pkgName + "::" + key
	if qualified != key {
		keys = append(keys, qualified)
	}
	return keys
}
