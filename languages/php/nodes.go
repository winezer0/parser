package php

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// extractNamespace 提取命名空间
func (h *PhpHandler) extractNamespace(node *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindPackage, name, int(node.StartPoint().Row)+1, int(node.StartPoint().Column), int(node.EndPoint().Row)+1, int(node.EndPoint().Column), "", nil, nil))
}

// extractInterface 提取接口
func (h *PhpHandler) extractInterface(node *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: "public"}
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindInterface, name, int(node.StartPoint().Row)+1, int(node.StartPoint().Column), int(node.EndPoint().Row)+1, int(node.EndPoint().Column), "", meta, nil))
	attrs := collectPHPAttributes(node, src)
	h.emitPHPAttributeEdges(attrs, id, em.FilePath, em.Result)
	h.emitPHPAttributeSemanticEdges(attrs, id, em.FilePath, em.Result)
}

// extractTrait 提取 trait
func (h *PhpHandler) extractTrait(node *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: "public", basetypes.MetaKind: "trait"}
	em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, int(node.StartPoint().Row)+1, int(node.StartPoint().Column), int(node.EndPoint().Row)+1, int(node.EndPoint().Column), "", meta, nil))
}

// extractEnum 提取枚举
func (h *PhpHandler) extractEnum(node *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(src)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: "public", basetypes.MetaKind: "enum"}
	em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, int(node.StartPoint().Row)+1, int(node.StartPoint().Column), int(node.EndPoint().Row)+1, int(node.EndPoint().Column), "", meta, nil))
}
