package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *JavaHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool, ifaceMethods map[string][]string) {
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

func (h *JavaHandler) emitClassMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool, enclosing interface{}, name string, startLine1 int) {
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
		basetypes.MetaScopeClass: className,
		basetypes.MetaVisibility: extractJavaVisibility(def.Node, src),
	}
	if javaMethodIsStatic(def.Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if rt := javaReturnTypeRaw(def.Node, src); rt != "" {
		meta[basetypes.MetaReturnType] = rt
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	argCount := langutils.CountFieldParameterRange(def.Node, "parameters", src)
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: argCount}))
	if def.Node != nil {
		if body := def.Node.ChildByFieldName("body"); body != nil {
			if len(em.Result.Nodes) > 0 {
				langutils.StampFunctionMetrics(em.Result.Nodes[len(em.Result.Nodes)-1], body, basetypes.LanguageJava)
			}
		}
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, startLine1, "type_parameter")
	}
	classID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  int(classNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}, em.Context)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: classID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine1}))
	if def.Node != nil && javaMethodHasAnnotation(def.Node, src, "Bean") {
		if rt, ok := meta[basetypes.MetaReturnType].(string); ok && rt != "" {
			toNode := basetypes.ToNode{ID: id, IsResolved: true}
			edge := em.Edge(tsemitter.EdgeSpec{From: classID, To: toNode, Kind: basetypes.EdgeProvides, Line: startLine1, Meta: map[string]any{basetypes.MetaProvidesFor: rt, basetypes.MetaBinding: "bean"}})
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
	h.emitJavaThrowsEdges(def.Node, src, id, em.FilePath, startLine1, em.Result)
	h.emitJavaFunctionShape(id, def.Node, src, em, startLine1)
}

func (h *JavaHandler) emitInterfaceMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool, enclosing interface{}, name string, startLine1 int, ifaceMethods map[string][]string) {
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
		basetypes.MetaReceiver:    ifaceName,
		basetypes.MetaScopeIface:  ifaceName,
		basetypes.MetaVisibility:  basetypes.VisibilityPublic,
		basetypes.MetaIsAbstract:  true,
		basetypes.MetaIsInterface: true,
	}
	if rt := javaReturnTypeRaw(def.Node, src); rt != "" {
		meta[basetypes.MetaReturnType] = rt
	}
	if doc := extractJavaDoc(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	argCount := langutils.CountFieldParameterRange(def.Node, "parameters", src)
	nodeAuto112 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: ifaceName, Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto112)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto112.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	id := nodeAuto112.ID
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, startLine1, "type_parameter")
	}
	ifaceID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       ifaceName,
		NodeKind:   basetypes.KindInterface,
		StartLine:  int(ifaceNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}, em.Context)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: ifaceID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine1}))
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
	h.emitJavaThrowsEdges(def.Node, src, id, em.FilePath, startLine1, em.Result)
	h.emitJavaFunctionShape(id, def.Node, src, em, startLine1)
}

func (h *JavaHandler) emitConstructor(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, annotationSeen map[string]bool) {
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
	argCount := langutils.CountFieldParameterRange(def.Node, "parameters", src)
	nodeAuto150 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto150)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto150.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto150.ID
	if tp := m.Captures["ctor.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	var typeID string
	if classNode != nil {
		typeID = basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  int(classNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}, em.Context)
	}
	if typeID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
	}
	h.emitJavaAnnotationEdges(javaCollectAnnotations(def.Node, src), id, em, annotationSeen)
	h.emitJavaThrowsEdges(def.Node, src, id, em.FilePath, def.StartLine+1, em.Result)
	h.emitJavaFunctionShape(id, def.Node, src, em, def.StartLine+1)
}

// emitLocalVariable emits a local variable declaration as a KindVariable node
// Reference Go emitVar: generates KindVariable node + EdgeDefines (from file node)
// Local variables are not deduplicated by name (same name in different scopes/lines should be independent)

func (h *JavaHandler) emitLocalVariable(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	name := m.Captures["lvar.name"].Text
	def := m.Captures["lvar.def"]
	if name == "" || def == nil {
		return
	}
	meta := map[string]any{}
	if typeCap := m.Captures["lvar.type"]; typeCap != nil && typeCap.Text != "" {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(typeCap.Text)
	}
	nodeAuto190 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindVariable, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto190)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto190.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

func (h *JavaHandler) emitEnumMember(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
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
	enumID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       enumName,
		NodeKind:   basetypes.KindType,
		StartLine:  int(enumNode.StartPoint().Row) + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}, em.Context)
	meta := map[string]any{basetypes.MetaReceiver: enumName}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{Kind: basetypes.KindEnumMember, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: enumName, Meta: meta, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: enumID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
}

func (h *JavaHandler) emitField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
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
	nodeAuto248 := em.Node(tsemitter.NodeSpec{Kind: fieldKind, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto248)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto248.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto248.ID
	// Persist constant value to ConstValues for indexer queries
	if fieldKind == basetypes.KindConstant {
		if v, ok := javaStaticFinalStringValue(def.Node, src); ok {
			value := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(value)
		}
	}
	var typeID string
	if classNode != nil {
		typeID = basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  int(classNode.StartPoint().Row) + 1,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		}, em.Context)
	}
	if typeID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
	}
}
