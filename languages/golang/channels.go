package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoChannelEdges 发射通道操作边
// 支持 send_statement（ch <- v）和 unary_expression（<-ch）两种入口
func (h *GoHandler) emitGoChannelEdges(ownerID string, stmt *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
	if stmt == nil {
		return
	}
	switch stmt.Type() {
	case "send_statement":
		h.emitGoChannelSend(ownerID, stmt, src, filePath, result)
	case "unary_expression":
		h.emitGoChannelRecv(ownerID, stmt, src, filePath, result)
	}
}

// emitGoChannelSend 发射通道发送边（ch <- value）
func (h *GoHandler) emitGoChannelSend(ownerID string, n *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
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
		Origin:   basetypes.OriginLocal,
	}
	line := int(n.StartPoint().Row) + 1
	edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeSends, filePath, line)
	edge.Origin = basetypes.OriginASTResolved
	result.AddEdge(edge)
}

// emitGoChannelRecv 发射通道接收边（<-ch）
func (h *GoHandler) emitGoChannelRecv(ownerID string, n *sitter.Node, src []byte, filePath string, result *basetypes.ExtractionResult) {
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
		Origin:   basetypes.OriginLocal,
	}
	line := int(n.StartPoint().Row) + 1
	edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeRecvs, filePath, line)
	edge.Origin = basetypes.OriginASTResolved
	result.AddEdge(edge)
}
