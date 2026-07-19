package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

// emitClass 鍙戝皠绫昏妭鐐广€?
func (h *KtHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	kind := basetypes.KindType
	meta := map[string]any{}
	if kotlinNodeHasChildType(def.Node, "interface") {
		kind = basetypes.KindInterface
	}
	if kotlinNodeHasChildType(def.Node, "enum_class_body") {
		meta[basetypes.MetaKind] = "enum"
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto25 := em.Node(basetypes.NodeSpec{Kind: kind, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto25)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto25.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto25.ID
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, em.Context, annotationSeen)
	h.emitKotlinTypeRelations(def.Node, src, em.FilePath, id, em.Result)
	h.emitKotlinEnumMembers(def.Node, src, em.FilePath, id, name, em.Result)
}

// emitObject 鍙戝皠 object 鑺傜偣銆?
func (h *KtHandler) emitObject(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	def := m.Captures["obj.def"]
	name := m.Captures["obj.name"].Text
	if name == "" {
		name = kotlinObjectName(def.Node, src)
	}
	if name == "" {
		return
	}
	meta := map[string]any{basetypes.MetaKind: "object"}
	owner := findEnclosingKotlinTypeOwner(def.Node)
	if kotlinIsCompanionObject(def.Node, src) {
		meta[basetypes.MetaKind] = "companion_object"
		if owner != nil {
			meta[basetypes.MetaReceiver] = kotlinContainerName(owner, src)
		}
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto52 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto52)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto52.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto52.ID
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, em.Context, annotationSeen)
	if ownerName, ok := meta[basetypes.MetaReceiver].(string); ok && ownerName != "" && owner != nil {
		ownerID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       ownerName,
			NodeKind:   basetypes.KindType,
			StartLine:  int(owner.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		}, em.Context)
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitMethod 鍙戝皠绫绘垨 object 鍐呯殑鏂规硶鑺傜偣銆?
func (h *KtHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	def := m.Captures["method.def"]
	container := findEnclosingKotlinContainer(def.Node)
	if container == nil {
		return
	}
	containerName := kotlinContainerName(container, src)
	if containerName == "" {
		// 浼寸敓瀵硅薄娌℃湁鍚嶇О鏃讹紝浣跨敤鐖剁骇绫诲悕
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
	dedupKey := containerName + "." + name
	if !em.TryAdd(em.DupeKey(dedupKey)) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: containerName}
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
	nodeAuto107 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: containerName, Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto107)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto107.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto107.ID
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, em.Context, annotationSeen)
	ownerKind := basetypes.KindType
	ownerNode := container
	if kotlinIsCompanionObject(container, src) {
		if owner := findEnclosingKotlinTypeOwner(container); owner != nil {
			ownerNode = owner
		}
	}
	ownerID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       containerName,
		NodeKind:   ownerKind,
		StartLine:  int(ownerNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// emitFunction 鍙戝皠鍑芥暟鑺傜偣銆?
func (h *KtHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	// 璺宠繃 class_body 鍐呴儴鐨?function_declaration锛堝凡鐢?emitMethod 浠?KindMethod 鍙戝皠锛岄伩鍏嶉噸澶嶏級
	if def.Node != nil && isInsideClassBody(def.Node) {
		return
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	params := kotlinParamNames(def.Node, src)
	var meta map[string]any
	if len(params) > 0 {
		meta = map[string]any{basetypes.MetaParams: params}
	}
	argCount := kotlinArgCount(def.Node, src)
	ret := kotlinReturnType(def.Node, src)
	if ret != "" {
		if meta == nil {
			meta = map[string]any{}
		}
		meta[basetypes.MetaReturnType] = ret
	}
	nodeAuto155 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto155)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto155.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto155.ID
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, em.Context, annotationSeen)
}

// emitProperty 鍙戝皠灞炴€ц妭鐐广€?
func (h *KtHandler) emitProperty(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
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
		if typeName := kotlinPropertyType(def.Node, src); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	if kotlinPropertyIsConst(def.Node, src) {
		kind = basetypes.KindConstant
	}
	dedupKey := name
	if container != nil {
		dedupKey = kotlinContainerName(container, src) + "." + name
	}
	if !em.TryAdd(em.DupeKey(dedupKey)) {
		return
	}
	nodeAuto198 := em.Node(basetypes.NodeSpec{Kind: kind, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: typeName, Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto198)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto198.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto198.ID
	// 鎸佷箙鍖栧父閲忓€煎埌 ConstValues
	if kind == basetypes.KindConstant {
		if v, ok := kotlinConstLiteralValue(def.Node, src); ok {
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
		ownerID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       kotlinContainerName(container, src),
			NodeKind:   ownerKind,
			StartLine:  int(ownerNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		}, em.Context)
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
	if fieldType, ok := meta[basetypes.MetaFieldType].(string); ok {
		h.emitKotlinTypedAsEdge(id, fieldType, em.FilePath, def.StartLine+1, em.Result)
	}
}
