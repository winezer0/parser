package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func emitCSharpWrites(filePath string, src []byte, root *sitter.Node, result *basetypes.ExtractionResult, tenv typeEnv, aliases csharpAliasMap) {
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	methodInfoIndex := buildCSharpMethodInfoIndex(result)
	fieldInfoIndex := buildCSharpFieldInfoIndex(result)
	walkCSharpTree(root, func(node *sitter.Node) {
		if !csharpIsWritableMemberAccess(node, src) {
			return
		}
		callerID := findEnclosingFunc(funcRanges, int(node.StartPoint().Row)+1)
		if callerID == "" {
			return
		}
		receiverNode := node.ChildByFieldName("expression")
		nameNode := node.ChildByFieldName("name")
		if receiverNode == nil || nameNode == nil {
			return
		}
		receiverType := resolveCSharpValueTypeFromNode(receiverNode, src, callerID, result, tenv, methodInfoIndex, fieldInfoIndex, aliases)
		if receiverType == "" {
			return
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			return
		}
		field := fieldInfoIndex[receiverType+"::"+name]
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
		if field.isStatic {
			edge.Meta[basetypes.MetaIsStaticAccess] = true
		}
		result.Edges = append(result.Edges, edge)
	})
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
