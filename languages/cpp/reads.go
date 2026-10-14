package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitCppReads(em *tsemitter.NodeEmitter, src []byte, nsMap cppNamespaceMap, funcRanges *funcRange, localTypeEnvs map[string]cppTypeEnv) {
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
		receiverType := cppStructuralReceiverType(receiverNode, cppStructuralReceiverContext{src, cppOwnerIDAt(node, owners), localTypeEnvs, typeIndex, methodIndex, fieldIndex})
		targetReceiver, meta := cppFieldReceiverEvidence(receiverNode, src, receiverType)
		if targetReceiver == "" {
			return
		}
		field := fieldIndex[receiverType+"::"+fieldName]
		toNode := cppFieldAccessTarget(field, targetReceiver, fieldName)
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, SourceNode: node, Meta: meta})
		result.AddEdge(edge)
	})
}

type cppStructuralReceiverContext struct {
	src     []byte
	ownerID string
	envs    map[string]cppTypeEnv
	types   map[string]bool
	methods cppMethodIndex
	fields  map[string]cppFieldInfo
}

// cppStructuralReceiverType follows declared field types across member chains.
func cppStructuralReceiverType(node *sitter.Node, context cppStructuralReceiverContext) string {
	if node == nil {
		return ""
	}
	if node.Type() == "field_expression" {
		parentType := cppStructuralReceiverType(cppFieldExpressionReceiverNode(node), context)
		if parentType == "" {
			return ""
		}
		fieldName := cppFieldExpressionFieldName(node, context.src)
		return cppNormalizeTypeName(context.fields[parentType+"::"+fieldName].fieldType)
	}
	return resolveCppValueTypeFromNode(node, context.src, context.ownerID, context.envs, context.types, context.methods)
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
