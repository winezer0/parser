package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CSharpHandler) emitCSharpWrites(expressions csharpExpressionContext, em *tsemitter.NodeEmitter, index *basetypes.SyntaxFacts) {
	src, result := expressions.src, expressions.result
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
	owners := buildCSharpFunctionBodyIndex(root, funcRanges, result, src)
	if expressions.owners != nil {
		owners = expressions.owners
	}
	fieldInfoIndex := buildCSharpFieldInfoIndex(result)
	for _, node := range index.Nodes("member_access_expression") {
		if !csharpIsWritableMemberAccess(node, src) {
			continue
		}
		callerID := csharpOwnerIDAt(node, owners, funcRanges)
		if callerID == "" {
			continue
		}
		receiverNode := node.ChildByFieldName("expression")
		nameNode := node.ChildByFieldName("name")
		if receiverNode == nil || nameNode == nil {
			continue
		}
		receiverType := expressions.forCaller(callerID).valueType(receiverNode)
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		field := fieldInfoIndex[receiverType+"::"+name]
		toNode, meta := csharpFieldAccessEvidence(field, receiverType, strings.TrimSpace(receiverNode.Content(src)), name)
		expressions.stampAliasEvidence(meta, receiverNode, strings.TrimSpace(receiverNode.Content(src)))
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeWrites, SourceNode: node, Meta: meta})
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
