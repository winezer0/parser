package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cWalkStructBody 遍历结构体 body 节点，发射字段节点和 member_of 边
func (h *CHandler) cWalkStructBody(bodyNode *sitter.Node, src []byte, filePath, classID, className string, seen map[string]bool, result *basetypes.ExtractionResult) {
	if bodyNode == nil {
		return
	}
	for index := 0; index < int(bodyNode.NamedChildCount()); index++ {
		child := bodyNode.NamedChild(index)
		if child == nil {
			continue
		}
		if child.Type() == "field_declaration" {
			h.cEmitField(child, src, filePath, classID, className, seen, result)
		}
	}
}

// cEmitField 发射单个字段节点
func (h *CHandler) cEmitField(node *sitter.Node, src []byte, filePath, classID, className string, seen map[string]bool, result *basetypes.ExtractionResult) {
	if node == nil {
		return
	}
	var fieldType string
	typeNode := node.ChildByFieldName("type")
	if typeNode != nil {
		fieldType = typeNode.Content(src)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil {
			continue
		}
		name := cFieldDeclaratorName(child, src)
		if name == "" {
			continue
		}
		startLine := int(child.StartPoint().Row) + 1
		id := basetypes.ToNode{
			FilePath: filePath, Name: name, NodeKind: basetypes.KindField,
			TypeName: className, StartLine: startLine, StartCol: int(child.StartPoint().Column), IsResolved: true,
		}.ToNodeID()
		if seen[id] {
			continue
		}
		seen[id] = true
		meta := map[string]any{basetypes.MetaReceiver: className}
		if fieldType != "" {
			meta[basetypes.MetaFieldType] = fieldType
		}
		fieldNode := &basetypes.Node{
			ID: id, Kind: basetypes.KindField, Name: name,
			FilePath: filePath, StartLine: startLine,
			EndLine: int(child.EndPoint().Row) + 1, Language: basetypes.LanguageC, Meta: meta,
			StartCol: int(child.StartPoint().Column), EndCol: int(child.EndPoint().Column),
		}
		result.AddNode(fieldNode)
		edge := &basetypes.Edge{
			From: id, To: classID,
			Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: int(child.StartPoint().Row) + 1,
		}
		result.AddEdge(edge)
	}
}

// cFieldDeclaratorName 从字段声明子节点中提取字段名
func cFieldDeclaratorName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "field_identifier":
		return node.Content(src)
	case "identifier":
		return node.Content(src)
	}
	return ""
}
