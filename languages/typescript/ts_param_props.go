package typescript

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitConstructorParamProp emits a constructor parameter property field node
// TypeScript constructor(public name: string) implicitly declares the parameter as a class field
// audit value: sensitive data implicit holding, taint propagation chain break detection
func (h *TSHandler) emitConstructorParamProp(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["param_prop.name"].Text
	def := m.Captures["param_prop.def"]
	if name == "" || def == nil {
		return
	}
	if !em.TryAdd(em.DupeKey("paramprop:" + name + ":" + strconv.FormatUint(uint64(def.Node.StartByte()), 10))) {
		return
	}
	className := findEnclosingTSContainer(def.Node, src)
	meta := map[string]any{
		basetypes.MetaReceiver:           className,
		basetypes.MetaIsConstructorParam: true,
	}
	if v := tsExtractVisibility(def.Node, src); v != "" {
		meta[basetypes.MetaVisibility] = v
	}
	if typeText := tsParamTypeRaw(def.Node, src); typeText != "" {
		meta[basetypes.MetaFieldType] = normalizeTypeName(typeText)
	}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindField, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil}))
	ownerID := tsIndexSignatureOwnerID(def.Node, className, em.Result)
	if ownerID == "" {
		return
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: em.Result.EndpointIdentity(ownerID), Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}
