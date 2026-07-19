package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *JavaHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool, ifaceMethods map[string][]string) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	startLine1 := def.StartLine + 1
	enclosing := findEnclosingJavaContainerAny(def.Node, "class_declaration", "interface_declaration", "enum_declaration")
	if enclosing != nil && enclosing.Type() == "class_declaration" {
		h.emitClassMethod(m, em, src, annotationSeen, enclosing, name, startLine1)
		return
	}
	if enclosing != nil && enclosing.Type() == "interface_declaration" {
		h.emitInterfaceMethod(m, em, src, annotationSeen, enclosing, name, startLine1, ifaceMethods)
		return
	}
	h.emitFlatMethod(m, em, src, annotationSeen, name, startLine1)
}

func (h *JavaHandler) emitClassMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool, enclosing interface{}, name string, startLine1 int) {
	def := m.Captures["method.def"]
	className := javaIdentifierName(enclosing.(*sitter.Node), src)
	if className == "" {
		return
	}
	classNode := enclosing.(*sitter.Node)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		"scope_class":            className,
		basetypes.MetaVisibility: extractJavaVisibility(def.Node, src),
	}
	if rt := javaReturnTypeRaw(def.Node, src); rt != "" {
		meta[basetypes.MetaReturnType] = rt
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	argCount := langutils.CountFieldNamedChildren(def.Node, "parameters")
	id := em.AddNode(basetypes.KindMethod, name, startLine1, def.StartCol, def.EndLine+1, def.EndCol, className, meta, argCount)
	if def.Node != nil {
		if body := def.Node.ChildByFieldName("body"); body != nil {
			if len(em.Result.Nodes) > 0 {
				langutils.StampFunctionMetrics(em.Result.Nodes[len(em.Result.Nodes)-1], body, basetypes.LanguageJava)
			}
		}
	}
	em.AddDefinesEdge(id, startLine1)
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, startLine1, "type_parameter")
	}
	classID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  int(classNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	em.AddMemberOfEdge(id, classID, startLine1)
	if def.Node != nil && javaMethodHasAnnotation(def.Node, src, "Bean") {
		if rt, ok := meta[basetypes.MetaReturnType].(string); ok && rt != "" {
			toNode := basetypes.ToNode{ID: id, IsResolved: true}
			edge := basetypes.MakeEdge(classID, toNode, basetypes.EdgeProvides, em.FilePath, startLine1)
			edge.Meta = map[string]any{basetypes.MetaProvidesFor: rt, basetypes.MetaBinding: "bean"}
			em.AddEdgeObj(edge)
		}
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaThrowsEdges(def.Node, src, id, em.FilePath, startLine1, em.Result)
	h.emitJavaFunctionShape(id, def.Node, src, em.FilePath, startLine1, em.Result)
}

func (h *JavaHandler) emitInterfaceMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool, enclosing interface{}, name string, startLine1 int, ifaceMethods map[string][]string) {
	def := m.Captures["method.def"]
	ifaceNode := enclosing.(*sitter.Node)
	ifaceName := javaIdentifierName(ifaceNode, src)
	if ifaceName == "" {
		return
	}
	ifaceMethods[ifaceName] = append(ifaceMethods[ifaceName], name)
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:   ifaceName,
		"scope_iface":            ifaceName,
		basetypes.MetaVisibility: "public",
		"is_abstract":            true,
		"is_interface":           true,
	}
	if rt := javaReturnTypeRaw(def.Node, src); rt != "" {
		meta[basetypes.MetaReturnType] = rt
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	argCount := langutils.CountFieldNamedChildren(def.Node, "parameters")
	id := em.AddNodeAndDefines(basetypes.KindMethod, name, startLine1, def.StartCol, def.EndLine+1, def.EndCol, ifaceName, meta, argCount)
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, startLine1, "type_parameter")
	}
	ifaceID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       ifaceName,
		NodeKind:   basetypes.KindInterface,
		StartLine:  int(ifaceNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	em.AddMemberOfEdge(id, ifaceID, startLine1)
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaThrowsEdges(def.Node, src, id, em.FilePath, startLine1, em.Result)
	h.emitJavaFunctionShape(id, def.Node, src, em.FilePath, startLine1, em.Result)
}

func (h *JavaHandler) emitConstructor(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["ctor.name"].Text
	def := m.Captures["ctor.def"]
	classNode := findEnclosingJavaContainerAny(def.Node, "class_declaration", "interface_declaration", "enum_declaration")
	className := ""
	if classNode != nil {
		className = javaIdentifierName(classNode, src)
	}
	if !em.TryAdd(em.DupeKey("<init>" + name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:      className,
		basetypes.MetaVisibility:    extractJavaVisibility(def.Node, src),
		basetypes.MetaIsConstructor: true,
	}
	argCount := langutils.CountFieldNamedChildren(def.Node, "parameters")
	id := em.AddNodeAndDefines(basetypes.KindMethod, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, className, meta, argCount)
	if tp := m.Captures["ctor.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	var typeID string
	if classNode != nil {
		typeID = basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  int(classNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
	}
	if typeID != "" {
		em.AddMemberOfEdge(id, typeID, def.StartLine+1)
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaThrowsEdges(def.Node, src, id, em.FilePath, def.StartLine+1, em.Result)
	h.emitJavaFunctionShape(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

// emitLocalVariable 发射局部变量声明为 KindVariable 节点
// 参考 Go emitVar：生成 KindVariable 节点 + EdgeDefines（从文件节点）
// 局部变量不按名称去重（同名变量在不同作用域/行应各自独立）
func (h *JavaHandler) emitLocalVariable(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	name := m.Captures["lvar.name"].Text
	def := m.Captures["lvar.def"]
	if name == "" || def == nil {
		return
	}
	meta := map[string]any{}
	if typeCap := m.Captures["lvar.type"]; typeCap != nil && typeCap.Text != "" {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(typeCap.Text)
	}
	em.AddNodeAndDefines(basetypes.KindVariable, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
}

func (h *JavaHandler) emitEnumMember(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["enum_member.name"].Text
	def := m.Captures["enum_member.def"]
	enumNode := findEnclosingJavaContainer(def.Node, "enum_declaration")
	if enumNode == nil {
		return
	}
	enumName := javaIdentifierName(enumNode, src)
	if enumName == "" {
		return
	}
	enumID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       enumName,
		NodeKind:   basetypes.KindType,
		StartLine:  int(enumNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	meta := map[string]any{basetypes.MetaReceiver: enumName}
	id := em.AddNode(basetypes.KindEnumMember, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, enumName, meta, nil)
	em.AddMemberOfEdge(id, enumID, def.StartLine+1)
}

func (h *JavaHandler) emitField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["fvar.name"].Text
	def := m.Captures["fvar.def"]
	classNode := findEnclosingJavaContainerAny(def.Node, "class_declaration", "interface_declaration", "enum_declaration")
	className := ""
	if classNode != nil {
		className = javaIdentifierName(classNode, src)
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		basetypes.MetaVisibility: extractJavaVisibility(def.Node, src),
	}
	if ty := def.Node.ChildByFieldName("type"); ty != nil {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(ty.Content(src))
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	if v, ok := javaStaticFinalStringValue(def.Node, src); ok {
		meta[basetypes.MetaValue] = v
	}
	fieldKind := basetypes.KindField
	if javaIsStaticFinal(def.Node, src) {
		fieldKind = basetypes.KindConstant
	}
	id := em.AddNodeAndDefines(fieldKind, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, className, meta, nil)
	// 持久化常量值到 ConstValues，供索引器查询使用
	if fieldKind == basetypes.KindConstant {
		if v, ok := javaStaticFinalStringValue(def.Node, src); ok {
			value := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(value)
		}
	}
	var typeID string
	if classNode != nil {
		typeID = basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  int(classNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}.ToNodeID()
	}
	if typeID != "" {
		em.AddMemberOfEdge(id, typeID, def.StartLine+1)
	}
}

func (h *JavaHandler) emitImport(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	importPath := strings.ReplaceAll(pathCap.Text, ".", "/")
	line := pathCap.StartLine + 1
	importSource := javaImportSource(pathCap.Text)
	importID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       importPath,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()

	node := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: importPath,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageJava,
		Meta: basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: importPath}, importSource),
	}
	em.AddNodeObj(node)

	toNode1 := basetypes.ToNode{ID: importID, IsResolved: true}
	edge := basetypes.MakeEdge(em.FileID, toNode1, basetypes.EdgeContains, em.FilePath, line)
	em.AddEdgeObj(edge)

	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: "", ImportType: basetypes.ImportTypePackage, IsResolved: true}
	toNode.PkgName = importPath
	edgeImport := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	edgeImport.Source = importSource
	em.AddEdgeObj(edgeImport)
}

func extractJavaParentClass(classNode *sitter.Node, src []byte) string {
	if classNode == nil {
		return ""
	}
	superclass := classNode.ChildByFieldName("superclass")
	if superclass == nil {
		return ""
	}
	for i := 0; i < int(superclass.NamedChildCount()); i++ {
		child := superclass.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier":
			return child.Content(src)
		case "generic_type", "scoped_type_identifier":
			text := strings.TrimSpace(child.Content(src))
			if idx := strings.IndexAny(text, "<"); idx > 0 {
				text = text[:idx]
			}
			if idx := strings.LastIndex(text, "."); idx > 0 {
				text = text[idx+1:]
			}
			return text
		}
	}
	return ""
}

func (h *JavaHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool, importsByName map[string]string) {
	name := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: extractJavaVisibility(def.Node, src)}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
	if tp := m.Captures["class.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	if parent := extractJavaParentClass(def.Node, src); parent != "" {
		meta[basetypes.MetaScopeParent] = parent
		var toNode basetypes.ToNode
		edgeSource := basetypes.SourceUnknown
		if imp, ok := importsByName[parent]; ok && imp != "" {
			toNode = basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: imp, Name: "", ImportType: basetypes.ImportTypeClass, IsResolved: true}
			toNode.PkgName = imp
			edgeSource = basetypes.SourceImport
		} else {
			toNode = basetypes.ToNode{NodeKind: basetypes.KindType, Name: parent, Language: basetypes.LanguageJava, IsResolved: false}
		}
		edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeExtends, em.FilePath, def.StartLine+1)
		edge.Source = edgeSource
		em.AddEdgeObj(edge)
	}
	h.extractJavaImplements(def.Node, src, em.FilePath, id, importsByName, em.Result)
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	h.emitJavaORMEdges(def.Node, src, id, name, em.FilePath, em.Result)
}

func (h *JavaHandler) emitInterface(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["iface.name"].Text
	def := m.Captures["iface.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaVisibility: extractJavaVisibility(def.Node, src)}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.AddNodeAndDefines(basetypes.KindInterface, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
	if tp := m.Captures["iface.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
	h.emitJavaGenericParamNodes(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *JavaHandler) emitEnum(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, annotationSeen map[string]bool) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaKind:       "enum",
		basetypes.MetaVisibility: extractJavaVisibility(def.Node, src),
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	id := em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em.FilePath, em.Result, annotationSeen)
}

func javaImportSource(path string) string {
	if strings.HasPrefix(path, "java.") || strings.HasPrefix(path, "javax.") {
		return basetypes.SourceStd
	}
	return basetypes.SourceImport
}
