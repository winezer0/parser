package php

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkPhpNodes 递归遍历 AST 节点，每个节点调用 fn 回调
// fn 返回 false 时停止递归该节点的子节点
func walkPhpNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkPhpNodes(node.NamedChild(i), fn)
	}
}

// phpFuncBody 从 AST 根节点中根据起始行查找函数/方法定义体
func phpFuncBody(node *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	if root == nil || node == nil {
		return nil
	}
	var result *sitter.Node
	var walkFn func(n *sitter.Node)
	walkFn = func(n *sitter.Node) {
		if n == nil || result != nil {
			return
		}
		switch n.Type() {
		case "function_definition", "method_declaration":
			if int(n.StartPoint().Row)+1 == node.StartLine {
				result = n.ChildByFieldName("body")
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walkFn(n.NamedChild(i))
		}
	}
	walkFn(root)
	return result
}

// emitPhpClosureNodes 遍历函数/方法体，查找匿名函数与箭头函数并发射闭包节点与边
func (h *PhpHandler) emitPhpClosureNodes(ownerID string, body *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkPhpNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "anonymous_function" && n.Type() != "arrow_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      basetypes.MakeClosureName(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguagePHP,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       node.ID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		return false
	})
}
