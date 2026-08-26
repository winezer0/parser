package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/c"
)

// cDeferredCall deferred function call processing
type cDeferredCall struct {
	name     string
	line     int
	argCount *basetypes.ArityRange
	node     *tsitter.Node
}

// cDeferredFieldExpr deferred processing field expression
type cDeferredFieldExpr struct {
	name    string
	argName string
	line    int
	isWrite bool
}

// cHandlerContext stores shared extraction state across handler stages.
type cHandlerContext struct {
	calls          []cDeferredCall
	funcRanges     *funcRange
	fieldExprs     []cDeferredFieldExpr
	tenv           map[string]map[string]string
	functionBodies *langutils.FunctionBodyIndex
}

const cHandlerCtxKey = "cHandlerContext"

// CHandler C language NodeHandler implementation
// CHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, and CallProcessor.
type CHandler struct {
	qAll *prequery.PreparedQuery // Precompiled query
}

// NewCHandler creates C language handler and pre-compiles tree-sitter query
func NewCHandler() *CHandler {
	lang := c.GetLanguage()
	return &CHandler{qAll: prequery.MustPreparedQuery(qCAll, lang)}
}

// Close releases the queries owned by the C handler.
func (h *CHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name
func (h *CHandler) Language() string { return basetypes.LanguageC }

// Extensions returns supported file extensions
func (h *CHandler) Extensions() []string { return []string{".c", ".h"} }

// Grammar returns the tree-sitter grammar object
func (h *CHandler) Grammar() *tsitter.Language { return c.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from a C source file
// Receive the emitter and context pre-created by Pipeline and control the EachMatch scheduling process by yourself
func (h *CHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	var calls []cDeferredCall
	var fieldExprs []cDeferredFieldExpr

	// Pass 1: Node extraction + delayed acquisition
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		switch {
		case m.Captures["func.def"] != nil:
			h.emitFunction(m, em, src)
		case m.Captures["proto.def"] != nil:
			h.emitPrototype(m, em, src)
		case m.Captures["struct.def"] != nil:
			structName := m.Captures["struct.name"].Text
			typeID := h.emitKindType(m, "struct", em, src)
			if bodyNode := m.Captures["struct.body"]; bodyNode != nil {
				h.cWalkStructBody(bodyNode.Node, src, typeID, structName, em.Seen, em)
			}
		case m.Captures["enum.def"] != nil:
			h.emitKindType(m, "enum", em, src)
		case m.Captures["typedef.def"] != nil:
			h.emitKindType(m, "typedef", em, src)
		case m.Captures["fptypedef.def"] != nil:
			h.emitFuncPtrTypedef(m, em)
		case m.Captures["include.def"] != nil:
			h.emitInclude(m, em)
		case m.Captures["macro.def"] != nil:
			h.emitMacro(m, em, false)
		case m.Captures["macrofn.def"] != nil:
			h.emitMacro(m, em, true)
		case m.Captures["call.expr"] != nil:
			expr := m.Captures["call.expr"]
			calls = append(calls, cDeferredCall{
				name:     m.Captures["call.name"].Text,
				line:     expr.StartLine + 1,
				argCount: cCallArgCount(expr.Node),
				node:     expr.Node,
			})
		case m.Captures["var.def"] != nil:
			h.emitVar(m, em, src)
		case m.Captures["field.expr"] != nil:
			expr := m.Captures["field.expr"]
			fieldExprs = append(fieldExprs, cDeferredFieldExpr{
				name:    m.Captures["field.name"].Text,
				argName: m.Captures["field.arg"].Text,
				line:    expr.StartLine + 1,
				isWrite: cIsFieldExprWrite(expr.Node),
			})
		}
	})

	// Build a type environment and store it in the handler context for later stages.
	funcRanges := buildFuncRanges(em.Result)
	tenv := cBuildTypeEnv(em.Root, src, funcRanges)
	functionBodies := langutils.BuildFunctionBodyIndexWithResolver(
		em.Root,
		funcRanges,
		cFindFunctionBody,
		"function_definition",
	)
	ctx.Set(cHandlerCtxKey, &cHandlerContext{
		calls:          calls,
		funcRanges:     funcRanges,
		fieldExprs:     fieldExprs,
		tenv:           tenv,
		functionBodies: functionBodies,
	})
}

// ProcessStructuralFacts emits C field reads and writes.
// ProcessStructuralFacts emits C field reads and writes.
func (h *CHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey)
	if !ok {
		return
	}
	h.cEmitFieldReads(em.FilePath, em.Result, hc.fieldExprs, hc.funcRanges, hc.tenv, em.Context)
	h.cEmitFieldWrites(em.FilePath, em.Result, hc.fieldExprs, hc.funcRanges, hc.tenv, em.Context)
}

// ProcessFullValueFlow emits complex C value propagation.
func (h *CHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	if ctx != nil {
		facts, candidates = ctx.GetFlowFactBuilder(), ctx.FullValueFlowCandidates
	}
	var fileIndex *basetypes.FileFactIndex
	if ctx != nil {
		fileIndex = ctx.GetFileFactIndex()
	}
	h.emitCDataflow(em, src, cFlowFull, facts, candidates, fileIndex, h.cFunctionBodies(em, ctx))
}

// ProcessBaseValueFlow emits bounded C assignments, arguments, and returns.
func (h *CHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	var fileIndex *basetypes.FileFactIndex
	if ctx != nil {
		fileIndex = ctx.GetFileFactIndex()
	}
	h.emitCDataflow(em, src, cFlowBase, facts, nil, fileIndex, h.cFunctionBodies(em, ctx))
	materializeCBaseFacts(facts, em)
}

// cFunctionBodies returns the one-pass function body index for the current file.
func (h *CHandler) cFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *langutils.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return langutils.BuildFunctionBodyIndexWithResolver(
		em.Root,
		buildFuncRanges(em.Result),
		cFindFunctionBody,
		"function_definition",
	)
}

// emitFunction emit function node
func (h *CHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaSignature: extractCSignature(def.Node, src)}
	stampCFunctionShape(def.Node, src, meta)
	nodeAuto142 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: cCallableArgCount(def.Node, src)})
	em.Result.AddNode(nodeAuto142)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto142.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto142.ID
	h.emitCFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
}

// emitPrototype emit function prototype node
func (h *CHandler) emitPrototype(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["proto.name"].Text
	def := m.Captures["proto.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{
		basetypes.MetaSignature: extractCSignature(def.Node, src),
		basetypes.MetaPrototype: true,
	}
	nodeAuto157 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: cCallableArgCount(def.Node, src)})
	em.Result.AddNode(nodeAuto157)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto157.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto157.ID
	h.emitCFunctionShapeSubGraph(id, def.Node, src, em, def.StartLine+1)
}

// emitKindType emit type node, return type node ID
func (h *CHandler) emitKindType(m prequery.QueryResult, prefix string, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures[prefix+".name"].Text
	def := m.Captures[prefix+".def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return em.DupeKey(name)
	}
	meta := map[string]any(nil)
	if prefix == "typedef" {
		meta = map[string]any{basetypes.MetaTypeAlias: true}
		if target := cTypedefUnderlyingType(def.Node, name, src); target != "" {
			meta[basetypes.MetaFieldType] = target
		}
	}
	nodeAuto168 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto168)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto168.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	if prefix == "typedef" {
		if target := cTypedefUnderlyingType(def.Node, name, src); target != "" {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageC, IsResolved: false}
			edge := basetypes.MakeEdge(nodeAuto168.ID, toNode, basetypes.EdgeAliases, em.FilePath, def.StartLine+1)
			edge.Origin = basetypes.OriginASTInferred
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
	return nodeAuto168.ID
}

func cTypedefUnderlyingType(node *tsitter.Node, alias string, src []byte) string {
	if node == nil {
		return ""
	}
	raw := strings.TrimSpace(node.Content(src))
	// tree-sitter-c may attach leading qualifiers such as `unsigned` to a
	// sibling node, so the typedef node's content can lose them. Prefer the
	// complete declaration line when it is available to preserve precision.
	if line := cTypedefSourceLine(node, src); strings.Contains(line, "typedef") {
		raw = strings.TrimSpace(line)
	}
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "typedef"))
	raw = strings.TrimSuffix(raw, ";")
	raw = strings.TrimSpace(strings.TrimSuffix(raw, alias))
	if raw == "" || strings.ContainsAny(raw, "{}()") {
		return ""
	}
	return cNormalizeTypeName(raw)
}

func cTypedefSourceLine(node *tsitter.Node, src []byte) string {
	lines := strings.Split(string(src), "\n")
	line := int(node.StartPoint().Row)
	if line < 0 || line >= len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[line])
}

// emitFuncPtrTypedef emit function pointer typedef node
func (h *CHandler) emitFuncPtrTypedef(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	name := m.Captures["fptypedef.name"].Text
	def := m.Captures["fptypedef.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaFunctionPointer: true}
	nodeAuto179 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto179)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto179.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

// emitInclude emits include nodes and edges
func (h *CHandler) emitInclude(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	pathCap := m.Captures["include.path"]
	raw := strings.TrimSpace(pathCap.Text)
	importType := "system"
	if strings.HasPrefix(raw, `"`) {
		importType = "quoted"
	}
	includePath := strings.Trim(strings.Trim(raw, `"`), "<>")
	line := pathCap.StartLine + 1
	importSource := cIncludeSource(importType)
	includePath, importSource = em.ApplyImportContext(includePath, importSource)
	node := &basetypes.Node{
		Kind:      basetypes.KindImport,
		Name:      includePath,
		FilePath:  em.FilePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageC,
		Meta:      basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaPath: includePath}, importSource),
		StartCol:  pathCap.StartCol, EndCol: pathCap.EndCol,
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))

	toNode1 := basetypes.ToNode{ID: node.ID, IsResolved: true}
	edge1 := basetypes.MakeEdge(em.FileID, toNode1, basetypes.EdgeContains, em.FilePath, line)
	em.Result.AddEdge(em.PrepareEdge(edge1))

	toNode2 := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: includePath, Name: includePath, ImportType: importType, Language: basetypes.LanguageC, IsResolved: false}
	edge2 := basetypes.MakeEdge(em.FileID, toNode2, basetypes.EdgeImports, em.FilePath, line)
	basetypes.ImportTargetClassification(importSource).ApplyToEdge(edge2)
	edge2.Meta = basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaIncludeKind: importType}, importSource)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		ImportPath: includePath, LocalName: includePath, ImportedName: includePath,
		StartLine: line, StartCol: pathCap.StartCol,
		BindingKind: basetypes.ImportBindingKindSideEffect,
	})
	em.Result.AddEdge(em.PrepareEdge(edge2))
}

// emitMacro emits a macro node
func (h *CHandler) emitMacro(m prequery.QueryResult, em *tsemitter.NodeEmitter, isFunc bool) {
	var name string
	var def *prequery.CapturedNode
	if isFunc {
		name = m.Captures["macrofn.name"].Text
		def = m.Captures["macrofn.def"]
	} else {
		name = m.Captures["macro.name"].Text
		def = m.Captures["macro.def"]
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto232 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindMacro, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto232)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto232.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

// emitVar emits variable/constant nodes (including constant value persistence)
func (h *CHandler) emitVar(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["var.name"].Text
	def := m.Captures["var.def"]
	kind := basetypes.KindVariable
	if cDeclIsConst(def.Node, src) {
		kind = basetypes.KindConstant
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto246 := em.Node(tsemitter.NodeSpec{Kind: kind, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto246)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto246.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto246.ID
	// Persist constant values ​​to ConstValues
	if kind == basetypes.KindConstant {
		if v, ok := cConstLiteralValue(def.Node, src); ok {
			constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(constValue)
		}
	}
}

// cConstLiteralValue extracts a string or numeric literal value from a C const declaration
func cConstLiteralValue(decl *tsitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "init_declarator" {
			continue
		}
		if val := c.ChildByFieldName("value"); val != nil {
			switch val.Type() {
			case "string_literal":
				return val.Content(src), true
			case "number_literal":
				return val.Content(src), true
			case "char_literal":
				return val.Content(src), true
			}
		}
	}
	return "", false
}

func cIncludeSource(importType string) basetypes.ModuleClass {
	if importType == "quoted" {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleStandardLibrary
}
