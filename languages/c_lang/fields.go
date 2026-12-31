package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cWalkStructBody traverses the structure body node, emits field nodes and member_of edges
func (h *CHandler) cWalkStructBody(bodyNode *sitter.Node, src []byte, classID, className string, em *tsemitter.NodeEmitter) {
	if bodyNode == nil {
		return
	}
	for index := 0; index < int(bodyNode.NamedChildCount()); index++ {
		child := bodyNode.NamedChild(index)
		if child == nil {
			continue
		}
		if child.Type() == "field_declaration" {
			h.cEmitField(child, src, classID, className, em)
		}
	}
}

// cEmitField emits a single field node
func (h *CHandler) cEmitField(node *sitter.Node, src []byte, classID, className string, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if node == nil {
		return
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		child := node.NamedChild(index)
		if child == nil || child.Equal(typeNode) {
			continue
		}
		name := cFieldDeclaratorName(child, src)
		if name == "" {
			continue
		}
		startLine := int(child.StartPoint().Row) + 1
		fieldType := cDeclaredTypeText(node, typeNode, child, name, src)
		meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaFieldType: fieldType}
		cStampDeclaration(meta, cDeclaratorIdentifier(child))
		fieldNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindField, Name: name, TypeName: className, FilePath: filePath,
			StartLine: startLine, EndLine: int(child.EndPoint().Row) + 1,
			Language: basetypes.LanguageC, Meta: meta,
			StartCol: basetypes.SourceColumnFromTreeSitterColumn(child.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(child.EndPoint().Column),
		})
		if em.Seen[fieldNode.ID] {
			continue
		}
		em.Seen[fieldNode.ID] = true
		result.AddNode(fieldNode)
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: fieldNode.ID, To: result.EndpointIdentity(classID),
			Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: int(child.StartPoint().Row) + 1,
		}))
	}
}

// cFieldDeclaratorName extracts the field name from the field declaration child node
func cFieldDeclaratorName(node *sitter.Node, src []byte) string {
	return cDeclaratorName(node, src)
}
