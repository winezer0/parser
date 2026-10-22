package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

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
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
			EndCol:   basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		if body := n.ChildByFieldName("body"); body != nil {
			h.emitCppClosureNodes(node.ID, body, src, em)
		}
		return false
	})
}

// cppLambdaCapturesName checks whether a lambda captures a value from its parent scope.
func cppLambdaCapturesName(lambda *sitter.Node, src []byte, name string) bool {
	captures := lambda.ChildByFieldName("captures")
	if captures == nil {
		return false
	}
	text := strings.TrimSpace(captures.Content(src))
	text = strings.TrimSuffix(strings.TrimPrefix(text, "["), "]")
	for _, item := range strings.Split(text, ",") {
		item = strings.TrimSpace(item)
		if item == "&" || item == "=" || strings.TrimSpace(strings.TrimPrefix(item, "&")) == name {
			return true
		}
	}
	return false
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
