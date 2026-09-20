package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkClassBodyForFields traverses class_body nodes, emits field nodes and member_of edges
func (h *JSHandler) walkClassBodyForFields(bodyNode *sitter.Node, src []byte, classID string, className string, em *tsemitter.NodeEmitter) {
	if bodyNode == nil {
		return
	}
	for i := 0; i < int(bodyNode.NamedChildCount()); i++ {
		child := bodyNode.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "field_definition" {
			h.emitFieldDefinition(child, src, classID, className, em)
		}
	}
}

// emitFieldDefinition emits a single field definition node and member_of edge
func (h *JSHandler) emitFieldDefinition(node *sitter.Node, src []byte, classID string, className string, em *tsemitter.NodeEmitter) {
	result := em.Result
	if node == nil {
		return
	}
	propNode := node.ChildByFieldName("property")
	if propNode == nil {
		return
	}
	name := propNode.Content(src)
	if name == "" {
		return
	}

	fieldNode := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindField, Name: name, TypeName: className,
		StartLine: int(propNode.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(propNode.StartPoint().Column),
		EndLine: int(propNode.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(propNode.EndPoint().Column),
		Language: basetypes.LanguageJavaScript, Meta: map[string]any{basetypes.MetaReceiver: className},
	})
	result.AddNode(fieldNode)

	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: fieldNode.ID, To: basetypes.ToNode{ID: classID, IsResolved: true},
		Kind: basetypes.EdgeMemberOf, Line: fieldNode.StartLine,
	}))
}
