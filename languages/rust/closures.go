package rust

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitRustClosureNodes Searches for closure_expression within the body node, emits closure nodes and member edges
func (h *RustHandler) emitRustClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	result := em.Result
	if body == nil {
		return
	}
	walkRustNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "closure_expression" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		startCol := basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
			StartLine: startLine, EndLine: int(n.EndPoint().Row) + 1, StartCol: startCol,
			Language: basetypes.LanguageRust, Meta: map[string]any{basetypes.MetaIsClosure: true},
		})
		result.AddNode(node)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: node.ID, To: basetypes.ToNode{ID: ownerID, IsResolved: true},
			Kind: basetypes.EdgeMemberOf, Line: startLine, Origin: basetypes.OriginASTResolved,
		}))
		return false
	})
}
