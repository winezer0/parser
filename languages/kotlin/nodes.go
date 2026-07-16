package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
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
		meta["kind"] = "enum"
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	id := em.AddNodeAndDefines(kind, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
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
		meta["kind"] = "companion_object"
		if owner != nil {
			meta[basetypes.MetaReceiver] = kotlinContainerName(owner, src)
		}
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	id := em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, annotationSeen)
	if ownerName, ok := meta[basetypes.MetaReceiver].(string); ok && ownerName != "" && owner != nil {
		ownerID := basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       ownerName,
			NodeKind:   basetypes.KindType,
			StartLine:  int(owner.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		}.ToNodeID()
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.AddEdgeObj(edge)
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
		meta["dispatch"] = "static"
		meta[basetypes.MetaOwnerObject] = kotlinObjectName(container, src)
	}
	params := kotlinParamNames(def.Node, src)
	if len(params) > 0 {
		meta["params"] = params
	}
	argCount := kotlinArgCount(def.Node, src)
	if ret := kotlinReturnType(def.Node, src); ret != "" {
		meta[basetypes.MetaReturnType] = ret
	}
	id := em.AddNodeAndDefines(basetypes.KindMethod, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, containerName, meta, argCount)
	h.emitKotlinFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitKotlinAnnotationEdges(def.Node, em.FilePath, id, src, em.Result, annotationSeen)
	ownerKind := basetypes.KindType
	ownerNode := container
	if kotlinIsCompanionObject(container, src) {
		if owner := findEnclosingKotlinTypeOwner(container); owner != nil {
			ownerNode = owner
		}
	}
	ownerID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       containerName,
		NodeKind:   ownerKind,
		StartLine:  int(ownerNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
	toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
	em.AddEdgeObj(edge)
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
	id := em.AddNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, argCount)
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
			meta["dispatch"] = "static"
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
	id := em.AddNodeAndDefines(kind, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, typeName, meta, nil)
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
		ownerID := basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       kotlinContainerName(container, src),
			NodeKind:   ownerKind,
			StartLine:  int(ownerNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		}.ToNodeID()
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeMemberOf, em.FilePath, def.StartLine+1)
		em.AddEdgeObj(edge)
	}
	if fieldType, ok := meta[basetypes.MetaFieldType].(string); ok {
		h.emitKotlinTypedAsEdge(id, fieldType, em.FilePath, def.StartLine+1, em.Result)
	}
}

// emitKotlinTypeRelations 发射 Kotlin 类型的 extends/implements 关系边。
func (h *KtHandler) emitKotlinTypeRelations(node *sitter.Node, src []byte, filePath string, fromID string, result *basetypes.ExtractionResult) {
	if node == nil {
		return
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child == nil || child.Type() != "delegation_specifier" {
			continue
		}
		typeName, isConstructor := kotlinDelegationType(child, src)
		if typeName == "" {
			continue
		}
		kind := basetypes.EdgeImplements
		if isConstructor {
			kind = basetypes.EdgeExtends
		}
		toNode := basetypes.ToNode{Name: typeName, Language: basetypes.LanguageKotlin, NodeKind: basetypes.KindType, IsResolved: false}
		result.AddEdge(basetypes.MakeEdge(fromID, toNode, kind, filePath, int(child.StartPoint().Row)+1))
	}
}

func kotlinDelegationType(node *sitter.Node, src []byte) (string, bool) {
	if node == nil {
		return "", false
	}
	text := strings.TrimSpace(node.Content(src))
	if text == "" {
		return "", false
	}
	isConstructor := strings.Contains(text, "(")
	if idx := strings.Index(text, "<"); idx >= 0 {
		text = text[:idx]
	}
	if idx := strings.Index(text, "("); idx >= 0 {
		text = text[:idx]
	}
	text = strings.TrimSpace(text)
	if idx := strings.LastIndex(text, "."); idx >= 0 {
		text = text[idx+1:]
	}
	return text, isConstructor
}

func (h *KtHandler) emitKotlinEnumMembers(node *sitter.Node, src []byte, filePath string, ownerID string, ownerName string, result *basetypes.ExtractionResult) {
	enumBody := kotlinFindChild(node, "enum_class_body")
	if enumBody == nil {
		return
	}
	for index := 0; index < int(enumBody.ChildCount()); index++ {
		entry := enumBody.Child(index)
		if entry == nil || entry.Type() != "enum_entry" {
			continue
		}
		entryName := kotlinContainerName(entry, src)
		if entryName == "" {
			continue
		}
		entryID := basetypes.ToNode{
			FilePath:   filePath,
			Name:       entryName,
			NodeKind:   basetypes.KindEnumMember,
			StartLine:  int(entry.StartPoint().Row) + 1,
			StartCol:   0,
			IsResolved: true,
		}.ToNodeID()
		enumMemberNode := &basetypes.Node{
			ID:        entryID,
			Kind:      basetypes.KindEnumMember,
			Name:      entryName,
			FilePath:  filePath,
			StartLine: int(entry.StartPoint().Row) + 1,
			StartCol:  int(entry.StartPoint().Column),
			EndLine:   int(entry.EndPoint().Row) + 1,
			EndCol:    int(entry.EndPoint().Column),
			Language:  basetypes.LanguageKotlin,
			Meta:      map[string]any{basetypes.MetaReceiver: ownerName},
		}
		result.AddNode(enumMemberNode)
		toNode := basetypes.ToNode{ID: ownerID, IsResolved: true}
		edge := basetypes.MakeEdge(entryID, toNode, basetypes.EdgeMemberOf, filePath, int(entry.StartPoint().Row)+1)
		result.AddEdge(edge)
	}
}

func (h *KtHandler) emitKotlinAnnotationEdges(node *sitter.Node, filePath string, fromID string, src []byte, result *basetypes.ExtractionResult, annotationSeen map[string]bool) {
	for _, ann := range kotlinCollectAnnotations(node, src) {
		langutils.EmitAnnotationEdge(fromID, basetypes.LanguageKotlin, ann.name, ann.args, filePath, ann.line, result, annotationSeen)
	}
}

func (h *KtHandler) emitKotlinTypedAsEdge(fromID string, rawType, filePath string, line int, result *basetypes.ExtractionResult) {
	typeName := normalizeKotlinTypeName(rawType)
	if typeName == "" {
		return
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: typeName, Source: basetypes.SourceExt, Language: basetypes.LanguageKotlin, IsResolved: true}
	edge := basetypes.MakeEdge(fromID, toNode, basetypes.EdgeTypedAs, filePath, line)
	edge.Origin = basetypes.OriginASTInferred
	result.AddEdge(edge)
}

type kotlinAnnotation struct {
	name string
	args string
	line int
}

func kotlinCollectAnnotations(node *sitter.Node, src []byte) []kotlinAnnotation {
	if node == nil {
		return nil
	}
	modifiers := kotlinFindChild(node, "modifiers")
	if modifiers == nil {
		return nil
	}
	var anns []kotlinAnnotation
	for index := 0; index < int(modifiers.ChildCount()); index++ {
		child := modifiers.Child(index)
		if child == nil || child.Type() != "annotation" {
			continue
		}
		text := strings.TrimSpace(child.Content(src))
		text = strings.TrimPrefix(text, "@")
		name := text
		args := ""
		if idx := strings.Index(text, "("); idx >= 0 {
			name = strings.TrimSpace(text[:idx])
			args = strings.TrimSpace(strings.TrimSuffix(text[idx+1:], ")"))
		}
		if idx := strings.LastIndex(name, "."); idx >= 0 {
			name = name[idx+1:]
		}
		if name == "" {
			continue
		}
		anns = append(anns, kotlinAnnotation{name: name, args: args, line: int(child.StartPoint().Row) + 1})
	}
	return anns
}

func kotlinPropertyIsConst(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	text := node.Content(src)
	return strings.Contains(text, "const val ")
}

func kotlinPropertyType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := node.Content(src)
	idx := strings.Index(text, ":")
	if idx < 0 {
		return ""
	}
	tail := strings.TrimSpace(text[idx+1:])
	for _, sep := range []string{"=", " by ", "{", "\n"} {
		if end := strings.Index(tail, sep); end >= 0 {
			tail = tail[:end]
		}
	}
	return strings.TrimSpace(tail)
}

// isInsideClassBody 检查 function_declaration 节点是否嵌套在 class_body 内部。
// class_body 内部的方法由 emitMethod 以 KindMethod 发射，此函数防止 emitFunction 发射重复的 KindFunction 节点。
// 与 Rust 的 isInsideImpl 同模式：向上遍历父节点，遇 class_body 返回 true；
// 遇到另一个 function_declaration（嵌套本地函数）或 source_file 则停止并返回 false。
func isInsideClassBody(node *sitter.Node) bool {
	for p := node.Parent(); p != nil; p = p.Parent() {
		switch p.Type() {
		case "class_body":
			return true
		case "function_declaration":
			// 嵌套本地函数 — 停止，不是类方法
			return false
		case "source_file":
			return false
		}
	}
	return false
}

// kotlinConstLiteralValue 从 Kotlin const val 声明中提取字符串或数字字面量值
func kotlinConstLiteralValue(decl *sitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		child := decl.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "variable_declaration", "modifiers", "binding_pattern_kind", "type_parameters", "getter", "setter", "type_constraints":
			continue
		}
		// 跳过等号（非命名节点），取第一个表达式子节点
		switch child.Type() {
		case "string_literal":
			return child.Content(src), true
		case "integer_literal":
			return child.Content(src), true
		case "real_literal":
			return child.Content(src), true
		case "boolean_literal":
			return child.Content(src), true
		case "character_literal":
			return child.Content(src), true
		}
	}
	return "", false
}
