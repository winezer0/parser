package csharp

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkCSharpNodes traverses AST nodes, and does not enter child nodes when fn returns false
func walkCSharpNodes(node *sitter.Node, fn func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !fn(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkCSharpNodes(node.NamedChild(i), fn)
	}
}

// emitCSharpClosureNodes iterates over lambda_expression and anonymous_function in the function body, emitting for each closure:
// - KindClosure node
// - EdgeMemberOf points to an external function
func (h *CSharpHandler) emitCSharpClosureNodes(ownerID string, ownerStartLine int, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	if body == nil {
		return
	}
	walkCSharpNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda_expression" && n.Type() != "anonymous_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := langnaming.MakeClosureName(startLine)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: closureName, TypeName: basetypes.ShortModuleName(ownerID),
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageCSharp, Meta: map[string]any{basetypes.MetaIsClosure: true},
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
