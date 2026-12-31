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
	if typeText := tsParamTypeRaw(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindField, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: ifaceName, Meta: meta, ArgCount: nil}))
	if ownerID := tsIndexSignatureOwnerID(def.Node, ifaceName, em.Result); ownerID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	}
}
