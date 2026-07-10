package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitGoStructFields 遍历 struct_type 节点的 field_declaration 列表
// 并为每个声明的字段发射一个 KindField 节点
func (h *GoHandler) emitGoStructFields(structNode *sitter.Node, src []byte, ownerID, ownerName, fileID string, em *basetypes.NodeEmitter) {
	if structNode == nil {
		return
	}
	var fieldList *sitter.Node
	for i := 0; i < int(structNode.ChildCount()); i++ {
		c := structNode.Child(i)
		if c != nil && c.Type() == "field_declaration_list" {
			fieldList = c
			break
		}
	}
	if fieldList == nil {
		return
	}
	for i := 0; i < int(fieldList.NamedChildCount()); i++ {
		decl := fieldList.NamedChild(i)
		if decl == nil || decl.Type() != "field_declaration" {
			continue
		}
		var nameNodes []*sitter.Node
		var typeNode *sitter.Node
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			c := decl.NamedChild(j)
			if c == nil {
				continue
			}
			switch c.Type() {
			case "field_identifier":
				nameNodes = append(nameNodes, c)
			case "type_identifier", "qualified_type", "pointer_type",
				"generic_type", "slice_type", "array_type", "map_type",
				"channel_type", "function_type", "interface_type", "struct_type":
				if typeNode == nil {
					typeNode = c
				}
			}
		}
		var fieldType string
		if typeNode != nil {
			fieldType = strings.TrimSpace(typeNode.Content(src))
		}
		if len(nameNodes) > 0 {
			for _, nm := range nameNodes {
				h.emitGoFieldNode(decl, nm, nm.Content(src), fieldType, ownerID, ownerName, fileID, src, em)
			}
			continue
		}
		if typeNode != nil {
			if fieldName := embeddedFieldName(typeNode, src); fieldName != "" {
				h.emitGoFieldNode(decl, typeNode, fieldName, fieldType, ownerID, ownerName, fileID, src, em)
				if target := canonicalizeGoTypeRef(fieldType); target != "" {
					var toNode basetypes.ToNode
					if existingID := em.FindNodeID(basetypes.KindType, target); existingID != "" {
						toNode = basetypes.ToNode{ID: existingID, IsResolved: true}
					} else {
						toNode = basetypes.MakeToNodeTYPE("", target, "")
					}
					edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeComposes, em.FilePath, int(typeNode.StartPoint().Row)+1)
					edge.Origin = basetypes.OriginASTInferred
					em.Result.AddEdge(edge)
				}
			}
		}
	}
}

// emitGoFieldNode 发射单个字段节点
func (h *GoHandler) emitGoFieldNode(decl, anchor *sitter.Node, fieldName, fieldType, ownerID, ownerName, fileID string, src []byte, em *basetypes.NodeEmitter) {
	startLine := int(anchor.StartPoint().Row) + 1
	endLine := int(decl.EndPoint().Row) + 1
	id := basetypes.BuildNodeID(em.FilePath, startLine, 0, basetypes.KindField, ownerName+"."+fieldName, em.PkgName, ownerName, nil)
	meta := map[string]any{
		basetypes.MetaReceiver:   ownerName,
		basetypes.MetaVisibility: VisibilityByCase(fieldName),
	}
	if fieldType != "" {
		meta[basetypes.MetaFieldType] = fieldType
	}
	if doc := ExtractDocAbove(src, int(anchor.StartPoint().Row), DocLangSlashSlash); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindField, Name: fieldName,
		TypeName: ownerName, PkgName: em.PkgName,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo, Meta: meta,
	}
	node.UpdateQualName(fieldName, basetypes.KindField)
	em.Result.AddNode(node)
	definesEdge := &basetypes.Edge{
		From: fileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: startLine,
	}
	em.Result.AddEdge(definesEdge)
	memberOfEdge := &basetypes.Edge{
		From: id, To: ownerID, Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: startLine,
	}
	em.Result.AddEdge(memberOfEdge)
}

// embeddedFieldName 返回嵌入字段类型的尾部标识符
func embeddedFieldName(typeNode *sitter.Node, src []byte) string {
	if typeNode == nil {
		return ""
	}
	switch typeNode.Type() {
	case "type_identifier":
		return typeNode.Content(src)
	case "pointer_type":
		for i := 0; i < int(typeNode.NamedChildCount()); i++ {
			if n := embeddedFieldName(typeNode.NamedChild(i), src); n != "" {
				return n
			}
		}
	case "qualified_type":
		for i := int(typeNode.NamedChildCount()) - 1; i >= 0; i-- {
			c := typeNode.NamedChild(i)
			if c != nil && c.Type() == "type_identifier" {
				return c.Content(src)
			}
		}
	case "generic_type":
		for i := 0; i < int(typeNode.NamedChildCount()); i++ {
			if n := embeddedFieldName(typeNode.NamedChild(i), src); n != "" {
				return n
			}
		}
	}
	return ""
}
