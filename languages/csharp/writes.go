package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CSharpHandler) emitCSharpWrites(filePath string, src []byte, result *basetypes.ExtractionResult, tenv typeEnv, aliases csharpAliasMap, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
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
		if !csharpIsWritableMemberAccess(node, src) {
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
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, Line: int(node.StartPoint().Row) + 1, Meta: meta})
		result.AddEdge(edge)
	}
}

func csharpIsWritableMemberAccess(node *sitter.Node, src []byte) bool {
	if node == nil || node.Type() != "member_access_expression" {
		return false
	}
	if node.ChildByFieldName("expression") == nil || node.ChildByFieldName("name") == nil {
		return false
	}
	parent := node.Parent()
	if parent == nil {
		return false
	}
	if parent.Type() == "assignment_expression" {
		left := parent.ChildByFieldName("left")
		return left != nil && left.Equal(node)
	}
	if parent.Type() == "postfix_unary_expression" || parent.Type() == "prefix_unary_expression" {
		text := strings.TrimSpace(parent.Content(src))
		if strings.HasPrefix(text, "++") || strings.HasPrefix(text, "--") || strings.HasSuffix(text, "++") || strings.HasSuffix(text, "--") {
			return true
		}
	}
	return false
}
