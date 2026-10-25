package php

import (
	"fmt"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractNamespace extracts the namespace.
func (h *PhpHandler) extractNamespace(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(fmt.Sprintf("%s:%d", name, node.StartByte()))) {
		return
	}
	nodeAuto18 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindPackage, Name: name, StartLine: int(node.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: int(node.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto18)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto18.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
}

// extractInterface extracts an interface.
func (h *PhpHandler) extractInterface(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(fmt.Sprintf("%s:%d", name, node.StartByte()))) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: basetypes.VisibilityPublic}
	nodeAuto32 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindInterface, Name: name, StartLine: int(node.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: int(node.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto32)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto32.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
	id := nodeAuto32.ID
	attrs := collectPHPAttributes(node, src)
	h.emitPHPAttributeEdges(attrs, id, em.FilePath, em.Result, em)
	h.emitPHPAttributeSemanticEdges(attrs, id, em.FilePath, em.Result, em)
	if body := h.findChildByType(node, "declaration_list"); body != nil {
		h.extractPhpMembers(body, src, em, name, id)
	}
}

// extractTrait extracts a trait.
func (h *PhpHandler) extractTrait(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(fmt.Sprintf("%s:%d", name, node.StartByte()))) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: basetypes.VisibilityPublic, basetypes.MetaKind: basetypes.SubKindTrait}
	nodeAuto49 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: int(node.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: int(node.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto49)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto49.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
	if body := h.findChildByType(node, "declaration_list"); body != nil {
		h.extractPhpMembers(body, src, em, name, nodeAuto49.ID)
	}
}

// extractEnum extracts an enum.
func (h *PhpHandler) extractEnum(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(fmt.Sprintf("%s:%d", name, node.StartByte()))) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: basetypes.VisibilityPublic, basetypes.MetaKind: basetypes.SubKindEnum}
	nodeAuto63 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: int(node.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), EndLine: int(node.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto63)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto63.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: int(node.StartPoint().Row) + 1}))
}
