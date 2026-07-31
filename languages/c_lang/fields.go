package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cWalkStructBody traverses the structure body node, emits field nodes and member_of edges
func (h *CHandler) cWalkStructBody(bodyNode *sitter.Node, src []byte, classID, className string, seen map[string]bool, em *tsemitter.NodeEmitter) {
	if bodyNode == nil {
		return
	}
	for index := 0; index < int(bodyNode.NamedChildCount()); index++ {
		child := bodyNode.NamedChild(index)
		if child == nil {
			continue
		}
		if child.Type() == "field_declaration" {
			h.cEmitField(child, src, classID, className, seen, em)
		}
	}
}

// cEmitField emits a single field node
func (h *CHandler) cEmitField(node *sitter.Node, src []byte, classID, className string, seen map[string]bool, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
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
		meta := map[string]any{basetypes.MetaReceiver: className}
		if fieldType != "" {
			meta[basetypes.MetaFieldType] = fieldType
		}
		fieldNode := &basetypes.Node{
			Kind:      basetypes.KindField,
			Name:      name,
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(child.EndPoint().Row) + 1,
			Language:  basetypes.LanguageC,
			Meta:      meta,
			StartCol:  int(child.StartPoint().Column), EndCol: int(child.EndPoint().Column),
		}
		fieldNode = em.PrepareNode(fieldNode)
		if seen[fieldNode.ID] {
			continue
		}
		seen[fieldNode.ID] = true
		result.AddNode(fieldNode)
		edge := &basetypes.Edge{
			From: fieldNode.ID, To: classID,
			Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: int(child.StartPoint().Row) + 1,
		}
		result.AddEdge(em.PrepareEdge(edge))
	}
}

// cFieldDeclaratorName extracts the field name from the field declaration child node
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
