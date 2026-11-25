package declarations

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaDeclarationDupeKey identifies one AST declaration across query matches.
func javaDeclarationDupeKey(em *tsemitter.NodeEmitter, node *sitter.Node) string {
	return em.DupeKey("declaration:" + strconv.FormatUint(uint64(node.StartByte()), 10))
}

// emitMethod emits Java declaration facts.
func (ctx *Context) emitMethod(m prequery.QueryResult) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	startLine1 := basetypes.SourceLineFromZeroBased(def.StartLine)
	enclosing := javasyntax.EnclosingContainerAny(def.Node, "class_declaration", "interface_declaration", "enum_declaration")
	if enclosing != nil && enclosing.Type() == "class_declaration" {
		ctx.emitClassMethod(m, enclosing, name, startLine1)
		return
	}
	if enclosing != nil && enclosing.Type() == "interface_declaration" {
		ctx.emitInterfaceMethod(m, enclosing, name, startLine1)
		return
	}
	ctx.emitFlatMethod(m, name, startLine1)
}

// emitClassMethod emits Java declaration facts.
func (ctx *Context) emitClassMethod(m prequery.QueryResult, enclosing *sitter.Node, name string, startLine1 int) {
	em := ctx.Emitter
	src := ctx.Source
	def := m.Captures["method.def"]
	className := javasyntax.IdentifierName(enclosing, src)
	if className == "" {
		return
	}
	classNode := enclosing
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:        className,
		basetypes.MetaReceiverBinding: basetypes.CallReceiverNone,
		basetypes.MetaScopeClass:      className,
		basetypes.MetaVisibility:      javasyntax.Visibility(def.Node, src),
	}
	if javasyntax.MethodIsStatic(def.Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if rt := javasyntax.ReturnTypeRaw(def.Node, src); rt != "" {
		meta[basetypes.MetaReturnType] = rt
	}
	if doc := javasyntax.Documentation(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	argCount := arity.CountFieldParameterRange(def.Node, "parameters", src)
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: argCount}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	if tp := m.Captures["method.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, startLine1, "type_parameter")
	}
	classID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  int(classNode.StartPoint().Row) + 1,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(classNode.StartPoint().Column),
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: classID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine1}))
	if def.Node != nil && javasyntax.MethodHasAnnotation(def.Node, src, "Bean") {
		if rt, ok := meta[basetypes.MetaReturnType].(string); ok && rt != "" {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: javasyntax.CanonicalTypeRef(rt), Language: basetypes.LanguageJava, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeProvides, Line: startLine1, Meta: map[string]any{basetypes.MetaProvidesFor: rt, basetypes.MetaBinding: "bean"}})
			em.Result.AddEdge(edge)
		}
	}
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
	ctx.emitJavaThrowsEdges(def.Node, id, startLine1)
	ctx.emitJavaFunctionShape(id, def.Node, startLine1)
}

// emitInterfaceMethod emits Java declaration facts.
func (ctx *Context) emitInterfaceMethod(m prequery.QueryResult, enclosing *sitter.Node, name string, startLine1 int) {
	em := ctx.Emitter
	src := ctx.Source
	ifaceMethods := ctx.InterfaceMethods
	def := m.Captures["method.def"]
	ifaceNode := enclosing
	ifaceName := javasyntax.IdentifierName(ifaceNode, src)
	if ifaceName == "" {
		return
	}
	ifaceMethods[ifaceName] = append(ifaceMethods[ifaceName], name)
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:        ifaceName,
		basetypes.MetaReceiverBinding: basetypes.CallReceiverNone,
		basetypes.MetaScopeIface:      ifaceName,
		basetypes.MetaVisibility:      basetypes.VisibilityPublic,
		basetypes.MetaIsAbstract:      true,
		basetypes.MetaIsInterface:     true,
	}
	if rt := javasyntax.ReturnTypeRaw(def.Node, src); rt != "" {
		meta[basetypes.MetaReturnType] = rt
	}
	if doc := javasyntax.Documentation(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	argCount := arity.CountFieldParameterRange(def.Node, "parameters", src)
	nodeAuto112 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: startLine1, StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: ifaceName, Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto112)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto112.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine1}))
	id := nodeAuto112.ID
	if tp := m.Captures["method.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, startLine1, "type_parameter")
	}
	ifaceID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       ifaceName,
			NodeKind:   basetypes.KindInterface,
			StartLine:  int(ifaceNode.StartPoint().Row) + 1,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(ifaceNode.StartPoint().Column),
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: ifaceID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine1}))
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
	ctx.emitJavaThrowsEdges(def.Node, id, startLine1)
	ctx.emitJavaFunctionShape(id, def.Node, startLine1)
}

// emitConstructor emits Java declaration facts.
func (ctx *Context) emitConstructor(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	name := m.Captures["ctor.name"].Text
	def := m.Captures["ctor.def"]
	classNode := javasyntax.EnclosingContainerAny(def.Node, "class_declaration", "interface_declaration", "enum_declaration")
	className := ""
	if classNode != nil {
		className = javasyntax.IdentifierName(classNode, src)
	}
	if !em.TryAdd(javaDeclarationDupeKey(em, def.Node)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:        className,
		basetypes.MetaReceiverBinding: basetypes.CallReceiverNone,
		basetypes.MetaVisibility:      javasyntax.Visibility(def.Node, src),
		basetypes.MetaIsConstructor:   true,
	}
	argCount := arity.CountFieldParameterRange(def.Node, "parameters", src)
	nodeAuto150 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMethod, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: argCount})
	em.Result.AddNode(nodeAuto150)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto150.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto150.ID
	if tp := m.Captures["ctor.type_params"]; tp != nil {
		declare.EmitGenericParams(id, tp.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine), "type_parameter")
	}
	var typeID string
	if classNode != nil {
		typeID =

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       className,
				NodeKind:   basetypes.KindType,
				StartLine:  int(classNode.StartPoint().Row) + 1,
				StartCol:   basetypes.SourceColumnFromTreeSitterColumn(classNode.StartPoint().Column),
				PkgName:    em.PkgName,
				TypeName:   "",
				ArgCount:   nil,
				IsResolved: true,
			})

	}
	if typeID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	}
	ctx.emitJavaAnnotationEdges(javasyntax.Annotations(def.Node, src), id)
	ctx.emitJavaThrowsEdges(def.Node, id, basetypes.SourceLineFromZeroBased(def.StartLine))
	ctx.emitJavaFunctionShape(id, def.Node, basetypes.SourceLineFromZeroBased(def.StartLine))
}

// EmitLocalVariable emits a local variable declaration as a KindVariable node
// Reference Go emitVar: generates KindVariable node + EdgeDefines (from file node)
// Local variables are not deduplicated by name (same name in different scopes/lines should be independent)

// EmitLocalVariable emits Java declaration facts.
func (ctx *Context) EmitLocalVariable(m prequery.QueryResult) {
	em := ctx.Emitter
	name := m.Captures["lvar.name"].Text
	def := m.Captures["lvar.def"]
	if name == "" || def == nil {
		return
	}
	meta := map[string]any{}
	if typeCap := m.Captures["lvar.type"]; typeCap != nil && typeCap.Text != "" {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(typeCap.Text)
	}
	nodeAuto190 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindVariable, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto190)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto190.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

// emitEnumMember emits Java declaration facts.
func (ctx *Context) emitEnumMember(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	name := m.Captures["enum_member.name"].Text
	def := m.Captures["enum_member.def"]
	enumNode := javasyntax.EnclosingContainer(def.Node, "enum_declaration")
	if enumNode == nil {
		return
	}
	enumName := javasyntax.IdentifierName(enumNode, src)
	if enumName == "" {
		return
	}
	enumID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       enumName,
			NodeKind:   basetypes.KindType,
			StartLine:  int(enumNode.StartPoint().Row) + 1,
			StartCol:   basetypes.SourceColumnFromTreeSitterColumn(enumNode.StartPoint().Column),
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	meta := map[string]any{basetypes.MetaReceiver: enumName}
	id := em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindEnumMember, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: enumName, Meta: meta, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: enumID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

// EmitField emits Java declaration facts.
func (ctx *Context) EmitField(m prequery.QueryResult) {
	em := ctx.Emitter
	src := ctx.Source
	name := m.Captures["fvar.name"].Text
	def := m.Captures["fvar.def"]
	classNode := javasyntax.EnclosingContainerAny(def.Node, "class_declaration", "interface_declaration", "enum_declaration")
	className := ""
	if classNode != nil {
		className = javasyntax.IdentifierName(classNode, src)
	}
	if !em.TryAdd(em.DupeKey(strconv.FormatUint(uint64(def.Node.StartByte()), 10) + ":" + name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaReceiver:   className,
		basetypes.MetaVisibility: javasyntax.Visibility(def.Node, src),
	}
	if ty := def.Node.ChildByFieldName("type"); ty != nil {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(ty.Content(src))
	}
	if doc := javasyntax.Documentation(def.Node, src); doc != "" {
		meta[basetypes.MetaDoc] = doc
	}
	if v, ok := javasyntax.StaticFinalStringValue(def.Node, src); ok {
		meta[basetypes.MetaValue] = v
	}
	fieldKind := basetypes.KindField
	if javasyntax.IsStaticFinal(def.Node, src) {
		fieldKind = basetypes.KindConstant
	}
	nodeAuto248 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: fieldKind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: className, Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto248)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto248.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto248.ID
	// Persist constant value to ConstValues for indexer queries
	if fieldKind == basetypes.KindConstant {
		if v, ok := javasyntax.StaticFinalStringValue(def.Node, src); ok {
			value := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(value)
		}
	}
	var typeID string
	if classNode != nil {
		typeID =

			em.ToNodeID(basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       className,
				NodeKind:   basetypes.KindType,
				StartLine:  int(classNode.StartPoint().Row) + 1,
				StartCol:   basetypes.SourceColumnFromTreeSitterColumn(classNode.StartPoint().Column),
				PkgName:    em.PkgName,
				TypeName:   "",
				ArgCount:   nil,
				IsResolved: true,
			})

	}
	if typeID != "" {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	}
}
