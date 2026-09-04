package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitInterfaceProperty emits an interface property field node
// TypeScript interface { host: string } defines a data contract
// audit value: API data entry modeling, configuration security tracking
func (h *TSHandler) emitInterfaceProperty(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["iface_field.name"].Text
	def := m.Captures["iface_field.def"]
	if name == "" || def == nil {
		return
	}
	ifaceName := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{
		basetypes.MetaReceiver:    ifaceName,
		basetypes.MetaIsInterface: true,
	}
	if typeText := extractTSTypeAnnotation(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: ifaceName, Meta: meta, ArgCount: nil}))
	typeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       ifaceName,
		NodeKind:   basetypes.KindInterface,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	toNode := basetypes.ToNode{ID: typeID, IsResolved: true}
	em.Result.AddEdge(em.PrepareEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1})))
}
