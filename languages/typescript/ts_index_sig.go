package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitClassIndexSignature emits a class index signature field node
// index signature [key: string]: any allows dynamic property access, a potential type-safety escape point
// audit value: marks deserialization vulnerability entry points, prototype pollution risks
func (h *TSHandler) emitClassIndexSignature(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["idx.name"].Text
	def := m.Captures["idx.def"]
	if name == "" || def == nil {
		return
	}
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		basetypes.MetaIsIndexSig: true,
	}
	if typeText := extractTSTypeAnnotation(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	typeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	em.Result.AddEdge(em.PrepareEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1})))
}

// extractTSTypeAnnotation extracts type text from a node type_annotation child
func extractTSTypeAnnotation(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	return typeNode.Content(src)
}
