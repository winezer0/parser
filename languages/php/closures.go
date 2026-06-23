package php

import (
	"strconv"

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
func emitPhpClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if body == nil {
		return
	}
	idx := 0
	walkPhpNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "anonymous_function" && n.Type() != "arrow_function" {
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
			ID:        basetypes.NodeString(closureID),
			Kind:      basetypes.KindClosure,
			Name:      "closure@" + strconv.Itoa(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguagePHP,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		})
		result.Edges = append(result.Edges, &basetypes.Edge{
			From:       basetypes.NodeString(closureID),
			To:         basetypes.NodeString(ownerID),
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		})
		return false
	})
}
