package kotlin

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	ktdecl "github.com/winezer0/parser/languages/kotlin/declarations"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// emitClass
func (h *KtHandler) emitClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	kind := basetypes.KindType
	meta := map[string]any{basetypes.MetaVisibility: ktdecl.Visibility(def.Node, src)}
	if kotlinNodeHasChildType(def.Node, "interface") {
		kind = basetypes.KindInterface
	}
	if kotlinNodeHasChildType(def.Node, "enum_class_body") {
		meta[basetypes.MetaKind] = basetypes.SubKindEnum
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto25 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: kind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto25)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto25.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto25.ID
	ktdecl.EmitAnnotations(def.Node, id, src, em, annotationSeen)
	ktdecl.EmitTypeRelations(def.Node, src, id, em)
	h.emitKotlinGenericParams(id, def.Node, src, em)
	ktdecl.EmitEnumMembers(def.Node, src, id, name, em)
}

// emitObject emits object nodes.
func (h *KtHandler) emitObject(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	def := m.Captures["obj.def"]
	name := ""
	if capture := m.Captures["obj.name"]; capture != nil {
		name = capture.Text
	}
	if name == "" {
		name = kotlinObjectName(def.Node, src)
	}
	if name == "" && def.Node != nil && def.Node.Type() == "companion_object" {
		name = "Companion"
	}
	if name == "" {
		return
	}
	meta := map[string]any{basetypes.MetaKind: basetypes.SubKindObject, basetypes.MetaVisibility: ktdecl.Visibility(def.Node, src)}
	owner := findEnclosingKotlinTypeOwner(def.Node)
	if kotlinIsCompanionObject(def.Node, src) {
		meta[basetypes.MetaKind] = basetypes.SubKindCompanionObject
		if owner != nil {
			meta[basetypes.MetaReceiver] = kotlinContainerName(owner, src)
		}
	}
	dedupName := name
	if def.Node != nil && def.Node.Type() == "companion_object" && owner != nil {
		dedupName = kotlinContainerName(owner, src) + "." + name
	}
	if !em.TryAdd(em.DupeKey(dedupName)) {
		return
	}
	nodeAuto52 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto52)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto52.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto52.ID
	ktdecl.EmitAnnotations(def.Node, id, src, em, annotationSeen)
	if ownerName, ok := meta[basetypes.MetaReceiver].(string); ok && ownerName != "" && owner != nil {
		ownerID :=

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       ownerName,
				NodeKind:   basetypes.KindType,
				StartLine:  int(owner.StartPoint().Row) + 1,
				StartCol:   0,
				PkgName:    em.PkgName,
				IsResolved: true,
			})

		toNode := basetypes.ToNode{ID: id, IsResolved: true}
		edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeContains, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
		em.Result.AddEdge(edge)
	}
}

// emitMethod object
func (h *KtHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	def := m.Captures["method.def"]
	container := findEnclosingKotlinContainer(def.Node)
	if container == nil {
		return
	}
	containerName := kotlinContainerName(container, src)
	if containerName == "" {
		// Companion objects may not have a direct container name.
		if kotlinIsCompanionObject(container, src) {
			if owner := findEnclosingKotlinTypeOwner(container); owner != nil {
				containerName = kotlinContainerName(owner, src)
			}
		}
		if containerName == "" {
			return
		}
	}
	name := m.Captures["method.name"].Text
	dedupKey := containerName + "." + name + ":" + strconv.Itoa(def.StartLine) + ":" + strconv.Itoa(def.StartCol)
	if !em.TryAdd(em.DupeKey(dedupKey)) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: containerName, basetypes.MetaVisibility: ktdecl.Visibility(def.Node, src)}
	meta[basetypes.MetaReceiverBinding] = basetypes.CallReceiverNone
	if kotlinIsCompanionObject(container, src) || container.Type() == "object_declaration" || strings.Contains(def.Node.Content(src), "@JvmStatic") {
		meta[basetypes.MetaIsStatic] = true
	}
	if kotlinIsCompanionObject(container, src) {
		meta[basetypes.MetaDispatch] = basetypes.MetaDispatchStatic
		meta[basetypes.MetaOwnerObject] = kotlinObjectName(container, src)
	}
	params := kotlinParamNames(def.Node, src)
	if len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	argCount := kotlinArgCount(def.Node, src)
	if ret := kotlinReturnType(def.Node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
	nodeAuto107 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: containerName, Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto107)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto107.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto107.ID
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	h.emitKotlinGenericParams(id, def.Node, src, em)
	ktdecl.EmitAnnotations(def.Node, id, src, em, annotationSeen)
	ownerKind := basetypes.KindType
	ownerNode := container
	if kotlinNodeHasChildType(container, "interface") {
		ownerKind = basetypes.KindInterface
	}
	if kotlinIsCompanionObject(container, src) {
		if owner := findEnclosingKotlinTypeOwner(container); owner != nil {
			ownerNode = owner
		}
	}
	ownerID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       containerName,
			NodeKind:   ownerKind,
			StartLine:  int(ownerNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
	em.Result.AddEdge(edge)
}

// emitFunction preserves distinct source declarations for overloaded functions.
func (h *KtHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	// class_body class_body function_declaration emitMethod KindMethod
	if def.Node != nil && ktdecl.IsMember(def.Node) {
		return
	}
	if !em.TryAdd(em.DupeKey(name + ":" + strconv.Itoa(def.StartLine) + ":" + strconv.Itoa(def.StartCol))) {
		return
	}
	params := kotlinParamNames(def.Node, src)
	meta := map[string]any{basetypes.MetaVisibility: ktdecl.Visibility(def.Node, src)}
	if len(params) > 0 {
		meta[basetypes.MetaParams] = params
	}
	argCount := kotlinArgCount(def.Node, src)
	ret := kotlinReturnType(def.Node, src)
	if ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
	if receiver := kotlinFindChild(def.Node, "receiver_type"); receiver != nil {
		if receiverName := strings.TrimSpace(receiver.Content(src)); receiverName != "" {
			meta[basetypes.MetaReceiver] = receiverName
		}
	}
	nodeAuto155 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto155)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto155.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto155.ID
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
	h.emitKotlinGenericParams(id, def.Node, src, em)
	ktdecl.EmitAnnotations(def.Node, id, src, em, annotationSeen)
}

// emitProperty Error?
func (h *KtHandler) emitProperty(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["prop.name"].Text
	def := m.Captures["prop.def"]
	container := findEnclosingKotlinContainer(def.Node)
	kind := basetypes.KindVariable
	meta := map[string]any{}
	typeName := ""
	if container != nil {
		kind = basetypes.KindField
		typeName = kotlinContainerName(container, src)
		meta[basetypes.MetaReceiver] = typeName
		if kotlinIsCompanionObject(container, src) {
			meta[basetypes.MetaDispatch] = basetypes.MetaDispatchStatic
			meta[basetypes.MetaOwnerObject] = kotlinObjectName(container, src)
		}
	}
	if typeCap := m.Captures["tprop.type"]; typeCap != nil {
		typeName := strings.TrimSpace(typeCap.Text)
		if typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	if _, ok := meta[basetypes.MetaFieldType]; !ok {
		if typeName := ktdecl.PropertyType(def.Node, src); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	if ktdecl.IsConst(def.Node, src) {
		kind = basetypes.KindConstant
	}
	dedupKey := name
	if container != nil {
		dedupKey = kotlinContainerName(container, src) + "." + name
	}
	if !em.TryAdd(em.DupeKey(dedupKey)) {
		return
	}
	nodeAuto198 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: kind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: typeName, Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto198)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto198.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto198.ID
	// ConstValues
	if kind == basetypes.KindConstant {
		if v, ok := ktdecl.ConstLiteralValue(def.Node, src); ok {
			constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(constValue)
		}
	}
	if container != nil {
		ownerKind := basetypes.KindType
		ownerNode := container
		if kotlinNodeHasChildType(container, "interface") {
			ownerKind = basetypes.KindInterface
		}
		if kotlinIsCompanionObject(container, src) {
			if owner := findEnclosingKotlinTypeOwner(container); owner != nil {
				ownerNode = owner
			}
		}
		ownerID :=

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       kotlinContainerName(container, src),
				NodeKind:   ownerKind,
				StartLine:  int(ownerNode.StartPoint().Row) + 1,
				StartCol:   0,
				PkgName:    em.PkgName,
				IsResolved: true,
			})

		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)})
		em.Result.AddEdge(edge)
	}
	if fieldType, ok := meta[basetypes.MetaFieldType].(string); ok {
		h.emitKotlinTypedAsEdge(id, fieldType, basetypes.SourceLineFromZeroBased(def.StartLine), em)
	}
}
