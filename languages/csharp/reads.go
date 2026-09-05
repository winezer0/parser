package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type csharpFieldInfo struct {
	id        string
	fieldType string
	isStatic  bool
}

type csharpFieldInfoIndex map[string]csharpFieldInfo

func buildCSharpFieldInfoIndex(result *basetypes.ExtractionResult) csharpFieldInfoIndex {
	index := make(csharpFieldInfoIndex)
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, node := range nodes {
				if node == nil || node.Kind != basetypes.KindField {
					continue
				}
				receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
				if receiver == "" || node.Name == "" {
					continue
				}
				fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
				isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
				index[receiver+"::"+node.Name] = csharpFieldInfo{id: node.ID, fieldType: normalizeCSharpTypeName(fieldType), isStatic: isStatic}
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || node.Name == "" {
			continue
		}
		fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
		isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
		index[receiver+"::"+node.Name] = csharpFieldInfo{
			id:        node.ID,
			fieldType: normalizeCSharpTypeName(fieldType),
			isStatic:  isStatic,
		}
	}
	return index
}

func (h *CSharpHandler) emitCSharpReads(filePath string, src []byte, result *basetypes.ExtractionResult, tenv typeEnv, aliases csharpAliasMap, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	root := em.Root
	if root == nil {
		return
	}
	if index == nil {
		if result != nil && result.FileFactIndex != nil && result.FileFactIndex.SyntaxFacts() != nil {
			index = result.FileFactIndex.SyntaxFacts()
		}
	}
	if index == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	methodInfoIndex := buildCSharpMethodInfoIndex(result)
	fieldInfoIndex := buildCSharpFieldInfoIndex(result)
	for _, node := range index.Nodes("member_access_expression") {
		if !csharpIsReadableMemberAccess(node, src) {
			continue
		}
		callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
		if callerID == "" {
			continue
		}
		receiverNode := node.ChildByFieldName("expression")
		nameNode := node.ChildByFieldName("name")
		if receiverNode == nil || nameNode == nil {
			continue
		}
		receiverType := resolveCSharpValueTypeFromNode(receiverNode, src, callerID, result, tenv, methodInfoIndex, fieldInfoIndex, aliases)
		if receiverType == "" {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		field := fieldInfoIndex[receiverType+"::"+name]
		if field.id == "" {
			continue
		}
		toNode := basetypes.ToNode{ID: field.id, IsResolved: true}
		meta := map[string]any{basetypes.MetaReceiverType: receiverType}
		if field.isStatic {
			meta[basetypes.MetaIsStaticAccess] = true
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, Line: int(node.StartPoint().Row) + 1, Meta: meta})
		result.AddEdge(edge)
	}
}

func csharpIsReadableMemberAccess(node *sitter.Node, src []byte) bool {
	if node == nil || node.Type() != "member_access_expression" {
		return false
	}
	if node.ChildByFieldName("expression") == nil || node.ChildByFieldName("name") == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return true
	}
	if parent.Type() == "invocation_expression" {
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
	if parent.Type() == "postfix_unary_expression" || parent.Type() == "prefix_unary_expression" {
		text := strings.TrimSpace(parent.Content(src))
		if strings.HasPrefix(text, "++") || strings.HasPrefix(text, "--") || strings.HasSuffix(text, "++") || strings.HasSuffix(text, "--") {
			return false
		}
	}
	return true
}

func resolveCSharpValueTypeFromNode(node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, methods csharpMethodInfoIndex, fields csharpFieldInfoIndex, aliases csharpAliasMap) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "invocation_expression":
		return inferCSharpInvocationReturnType(node, src, callerID, result, tenv, methods, aliases)
	case "member_access_expression":
		return inferCSharpMemberAccessType(node, src, callerID, result, tenv, methods, fields, aliases)
	default:
		return resolveCSharpReceiverTypeFromText(strings.TrimSpace(node.Content(src)), node, src, callerID, result, tenv, aliases)
	}
}

func inferCSharpMemberAccessType(node *sitter.Node, src []byte, callerID string, result *basetypes.ExtractionResult, tenv typeEnv, methods csharpMethodInfoIndex, fields csharpFieldInfoIndex, aliases csharpAliasMap) string {
	if node == nil || node.Type() != "member_access_expression" {
		return ""
	}
	receiverNode := node.ChildByFieldName("expression")
	nameNode := node.ChildByFieldName("name")
	if receiverNode == nil || nameNode == nil {
		return ""
	}
	receiverType := resolveCSharpValueTypeFromNode(receiverNode, src, callerID, result, tenv, methods, fields, aliases)
	if receiverType == "" {
		return ""
	}
	name := strings.TrimSpace(nameNode.Content(src))
	if name == "" {
		return ""
	}
	field := fields[receiverType+"::"+name]
	return field.fieldType
}
