package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
)

// emitClass 发射类节点。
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
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(kind, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil))
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, annotationSeen)
	h.emitKotlinTypeRelations(def.Node, src, em.FilePath, id, em.Result)
	h.emitKotlinEnumMembers(def.Node, src, em.FilePath, id, name, em.Result)
}

// emitObject 发射 object 节点。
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
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil))
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, annotationSeen)
	if ownerName, ok := meta[basetypes.MetaReceiver].(string); ok && ownerName != "" && owner != nil {
		ownerID := em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       ownerName,
			NodeKind:   basetypes.KindType,
			StartLine:  int(owner.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		})
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
}

// emitMethod 发射类或 object 内的方法节点。
func (h *KtHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	def := m.Captures["method.def"]
	container := findEnclosingKotlinContainer(def.Node)
	if container == nil {
		return
	}
	containerName := kotlinContainerName(container, src)
	if containerName == "" {
		// 伴生对象没有名称时，使用父级类名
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
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindMethod, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, containerName, meta, argCount))
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, annotationSeen)
	ownerKind := basetypes.KindType
	ownerNode := container
	if kotlinIsCompanionObject(container, src) {
		if owner := findEnclosingKotlinTypeOwner(container); owner != nil {
			ownerNode = owner
		}
	}
	ownerID := em.ToNodeID(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       containerName,
		NodeKind:   ownerKind,
		StartLine:  int(ownerNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	})
	toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
	em.Result.AddEdge(em.PrepareEdgeObj(edge))
}

// emitFunction 发射函数节点。
func (h *KtHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	// 跳过 class_body 内部的 function_declaration（已由 emitMethod 以 KindMethod 发射，避免重复）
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
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, argCount))
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, annotationSeen)
}

// emitProperty 发射属性节点。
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
	id := em.Result.AddNodeEdge(em.NewNodeAndDefines(kind, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, typeName, meta, nil))
	// 持久化常量值到 ConstValues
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
		ownerID := em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       kotlinContainerName(container, src),
			NodeKind:   ownerKind,
			StartLine:  int(ownerNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		})
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.Result.AddEdge(em.PrepareEdgeObj(edge))
	}
	if fieldType, ok := meta[basetypes.MetaFieldType].(string); ok {
		h.emitKotlinTypedAsEdge(id, fieldType, em.FilePath, def.StartLine+1, em.Result)
	}
}
