package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoChannelEdges emits channel operation edges
// Supports send_statement (ch <- v) and unary_expression (<-ch) entry points
func (h *GoHandler) emitGoChannelEdges(ownerID string, stmt *sitter.Node, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	if stmt == nil {
		return
	}
	switch stmt.Type() {
	case "send_statement":
		h.emitGoChannelSend(ownerID, stmt, src, filePath, em)
	case "unary_expression":
		h.emitGoChannelRecv(ownerID, stmt, src, filePath, em)
	}
}

// emitGoChannelSend emits a channel send edge (ch <- value)
func (h *GoHandler) emitGoChannelSend(ownerID string, n *sitter.Node, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	chanNode := n.ChildByFieldName("channel")
	if chanNode == nil {
		return
	}
	chanName := chanNode.Content(src)
	if chanName == "" {
		return
	}
	toNode := basetypes.ToNode{
		Name:     chanName,
		NodeKind: basetypes.KindVariable,
	}
	line := int(n.StartPoint().Row) + 1
	edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeSends, Line: line, Origin: basetypes.OriginASTResolved, Classification: basetypes.TargetClassification{

		// emitGoChannelRecv emits a channel receive edge (<-ch)
		ModuleClass: basetypes.ModuleLocalProject}})

	em.Result.AddEdge(edge)
}

func (h *GoHandler) emitGoChannelRecv(ownerID string, n *sitter.Node, src []byte, filePath string, em *tsemitter.NodeEmitter) {
	op := n.ChildByFieldName("operator")
	if op == nil || op.Content(src) != "<-" {
		return
	}
	operand := n.ChildByFieldName("operand")
	if operand == nil {
		return
	}
	chanName := operand.Content(src)
	if chanName == "" {
		return
	}
	toNode := basetypes.ToNode{
		Name:     chanName,
		NodeKind: basetypes.KindVariable,
	}
	line := int(n.StartPoint().Row) + 1
	edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeRecvs, Line: line, Origin: basetypes.OriginASTResolved, Classification: basetypes.TargetClassification{ModuleClass: basetypes.ModuleLocalProject}})

	em.Result.AddEdge(edge)
}
