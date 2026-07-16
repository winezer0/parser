package javascript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// walkClassBodyForFields 遍历 class_body 节点，发射字段节点和 member_of 边
func (h *JSHandler) walkClassBodyForFields(bodyNode *sitter.Node, src []byte, filePath string, classID string, className string, pkgName string, result *basetypes.ExtractionResult) {
	if bodyNode == nil {
		return
	}
	for i := 0; i < int(bodyNode.NamedChildCount()); i++ {
		child := bodyNode.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "field_definition" {
			h.emitFieldDefinition(child, src, filePath, classID, className, pkgName, result)
		}
	}
}

// emitFieldDefinition 发射单个字段定义节点和 member_of 边
func (h *JSHandler) emitFieldDefinition(node *sitter.Node, src []byte, filePath string, classID string, className string, pkgName string, result *basetypes.ExtractionResult) {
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
	id := basetypes.ToNode{
		FilePath:   filePath,
		Name:       name,
		NodeKind:   basetypes.KindField,
		StartLine:  int(propNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    pkgName,
		TypeName:   className,
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID() //TODO 需要优化为 Node{}.UpdateID().UpdateQualName() 减少冗余代码
	fieldNode := &basetypes.Node{
		ID: id, Kind: basetypes.KindField, Name: name,
		TypeName: className, PkgName: pkgName,
		FilePath: filePath, StartLine: int(propNode.StartPoint().Row) + 1,
		StartCol: int(propNode.StartPoint().Column),
		EndLine:  int(propNode.EndPoint().Row) + 1, EndCol: int(propNode.EndPoint().Column), Language: basetypes.LanguageJavaScript,
		Meta: map[string]any{basetypes.MetaReceiver: className},
	}
	fieldNode.UpdateQualName(name, basetypes.KindField)
	result.AddNode(fieldNode)
	edgeMemberOf := &basetypes.Edge{
		From: id, To: classID,
		Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: int(propNode.StartPoint().Row) + 1,
	}
	result.AddEdge(edgeMemberOf)
}
