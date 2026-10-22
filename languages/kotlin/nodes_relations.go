package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitKotlinTypeRelations emits extends/implements relationships of Kotlin types.
func (h *KtHandler) emitKotlinTypeRelations(node *sitter.Node, src []byte, fromID string, em *tsemitter.NodeEmitter) {
	if node == nil {
		return
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child == nil || child.Type() != "delegation_specifier" {
			continue
		}
		typeName, isConstructor := kotlinDelegationType(child, src)
		if typeName == "" {
			continue
		}
		kind := basetypes.EdgeImplements
		if isConstructor {
			kind = basetypes.EdgeExtends
		}
		targetKind := basetypes.KindType
		if kind == basetypes.EdgeImplements {
			targetKind = basetypes.KindInterface
		}
		toNode := basetypes.ToNode{Name: typeName, Language: basetypes.LanguageKotlin, NodeKind: targetKind, IsResolved: false}
		meta := map[string]any(nil)
		if kind == basetypes.EdgeImplements {
			meta = basetypes.RelationSubtypeMeta(basetypes.RelationSubtypeInterfaceImpl)
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fromID, To: toNode, Kind: kind, Line: int(child.StartPoint().Row) + 1, Meta: meta,
		}))
	}
}

func kotlinDelegationType(node *sitter.Node, src []byte) (string, bool) {
	if node == nil {
		return "", false
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return "", false
	}
	isConstructor := strings.Contains(text, "(")
	if idx := strings.Index(text, "<"); idx >= 0 {
		text = text[:idx]
	}
	if idx := strings.Index(text, "("); idx >= 0 {
		text = text[:idx]
	}
	text = strings.TrimSpace(text)
	if idx := strings.LastIndex(text, "."); idx >= 0 {
		text = text[idx+1:]
	}
	return text, isConstructor
}

func (h *KtHandler) emitKotlinEnumMembers(node *sitter.Node, src []byte, ownerID string, ownerName string, em *tsemitter.NodeEmitter) {
	enumBody := kotlinFindChild(node, "enum_class_body")
	if enumBody == nil {
		return
	}
	for index := 0; index < int(enumBody.ChildCount()); index++ {
		entry := enumBody.Child(index)
		if entry == nil || entry.Type() != "enum_entry" {
			continue
		}
		entryName := kotlinContainerName(entry, src)
		if entryName == "" {
			continue
		}
		enumMemberNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindEnumMember, Name: entryName,
			StartLine: int(entry.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(entry.StartPoint().Column),
			EndLine: int(entry.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(entry.EndPoint().Column),
			Language: basetypes.LanguageKotlin, Meta: map[string]any{basetypes.MetaReceiver: ownerName},
		})
		em.Result.AddNode(enumMemberNode)
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: enumMemberNode.ID, To: toNode, Kind: basetypes.EdgeMemberOf, Line: int(entry.StartPoint().Row) + 1}))
	}
}
