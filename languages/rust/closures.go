package rust

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitRustClosureNodes 在 body 节点内查找 closure_expression，发射闭包节点和成员边
func emitRustClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	idx := 0
	walkRustNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "closure_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		offset := startLine
		if ownerStartLine > 0 {
			offset = startLine - ownerStartLine + 1
		}
		closureID := string(ownerID) + "#closure@+" + strconv.Itoa(offset)
		if idx > 0 {
			closureID += "#" + strconv.Itoa(idx)
		}
		idx++
		result.Nodes = append(result.Nodes, &basetypes.Node{
			ID: basetypes.NodeString(closureID), Kind: basetypes.KindClosure,
			Name:     "closure@" + strconv.Itoa(startLine),
			FilePath: filePath, StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageRust, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		result.Edges = append(result.Edges, &basetypes.Edge{
			From: basetypes.NodeString(closureID), To: basetypes.NodeString(ownerID),
			Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine,
			Origin: basetypes.OriginASTResolved,
		})
		return false
	})
}

// rustFuncBody 在根 AST 中查找与 node 对应的函数/方法定义的 block 体
func rustFuncBody(node *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	if root == nil || node == nil {
		return nil
	}
	targetLine := node.StartLine
	var found *sitter.Node
	walkRustNodes(root, func(n *sitter.Node) bool {
		if n.Type() != "function_item" {
			return true
		}
		if int(n.StartPoint().Row)+1 != targetLine {
			return true
		}
		found = n.ChildByFieldName("body")
		return false
	})
	return found
}
