package java

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkJavaNodes traverses AST nodes, does not enter children when fn returns false
func walkJavaNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkJavaNodes(node.NamedChild(i), fn)
	}
}

// emitJavaClosureNodes traverses lambda_expression closures in function body, emits KindClosure + EdgeMemberOf
func (h *JavaHandler) emitJavaClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	if body == nil {
		return
	}
	walkJavaNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := langnaming.MakeClosureName(startLine)
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindClosure, Name: closureName, TypeName: basetypes.ShortModuleName(ownerID),
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageJava, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		closureID := node.ID
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: closureID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		return false
	})
}
