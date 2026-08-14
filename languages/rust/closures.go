package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitRustClosureNodes Searches for closure_expression within the body node, emits closure nodes and member edges
func (h *RustHandler) emitRustClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkRustNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "closure_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind:     basetypes.KindClosure,
			Name:     basetypes.MakeClosureName(startLine),
			FilePath: filePath, StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1,
			Language: basetypes.LanguageRust, Meta: map[string]any{basetypes.MetaIsClosure: true},
			StartCol: 0, EndCol: 0,
		}
		node = em.PrepareNode(node)
		result.AddNode(node)
		edge := &basetypes.Edge{
			From: node.ID, To: ownerID,
			Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine,
			Origin: basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		return false
	})
}
