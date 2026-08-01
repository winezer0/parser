package csharp

import (
	"github.com/winezer0/parser/basetypes"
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
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkCSharpNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda_expression" && n.Type() != "anonymous_function" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		closureName := basetypes.MakeClosureName(startLine)
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      closureName,
			TypeName:  basetypes.ShortModuleName(ownerID),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguageCSharp,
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

// csharpFuncBody finds the function/method body from the AST root node
func csharpFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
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
