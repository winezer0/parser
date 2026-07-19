package javascript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkJSNodes 遍历 AST 节点，fn 返回 false 时不进入子节点
func walkJSNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJSNodes(node.NamedChild(i), fn)
	}
}

// emitJSClosureNodes 遍历函数体中的 arrow_function 闭包，发射 KindClosure + EdgeMemberOf
func (h *JSHandler) emitJSClosureNodes(ownerID string, body *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkJSNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "arrow_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := basetypes.MakeClosureName(startLine)
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      closureName,
			FilePath:  filePath,
			StartLine: startLine,
			StartCol:  int(n.StartPoint().Column),
			EndLine:   int(n.EndPoint().Row) + 1,
			EndCol:    int(n.EndPoint().Column),
			Language:  basetypes.LanguageJavaScript,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		}
		node = em.PrepareNode(node)
		closureID := node.ID
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       closureID,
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
