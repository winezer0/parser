package cpp

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppFuncBody finds function/method body from the AST root node
func cppFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	var findDecl func(*sitter.Node) *sitter.Node
	findDecl = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		startLine := int(node.StartPoint().Row) + 1
		endLine := int(node.EndPoint().Row) + 1
		if startLine == n.StartLine && endLine == n.EndLine {
			if body := node.ChildByFieldName("body"); body != nil {
				return body
			}
			return nil
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := findDecl(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	return findDecl(root)
}

// emitCppClosureNodes traverses lambda_expression in function body, emits for each closure:
//   - KindClosure node
//   - EdgeMemberOf pointing to the outer function
func (h *CppHandler) emitCppClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	walkCppNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := em.Node(tsemitter.NodeSpec{
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		return false
	})
}

// walkCppNodes traverses AST nodes, calls visit callback for each node
func walkCppNodes(node *sitter.Node, visit func(*sitter.Node) bool) {
	if node == nil {
		return
	}
	if !visit(node) {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkCppNodes(node.NamedChild(i), visit)
	}
}
