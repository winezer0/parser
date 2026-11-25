package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	clexical "github.com/winezer0/parser/languages/c_lang/lexical"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	sharedlexical "github.com/winezer0/parser/modelutils/lexical"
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
	argNode *tsitter.Node
	node    *tsitter.Node
}

// cHandlerContext stores shared extraction state across handler stages.
type cHandlerContext struct {
	calls          []cDeferredCall
	funcRanges     *funcRange
	fieldExprs     []cDeferredFieldExpr
	tenv           *cDeclarationContext
	functionBodies *functions.FunctionBodyIndex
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
	em.Result.LexicalSnapshot = clexical.Build(em.Root, src)
	if err := sharedlexical.Prepare(em.Result); err != nil {
		panic(err)
	}
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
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
				h.cWalkStructBody(bodyNode.Node, src, typeID, structName, em)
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
				name:     cCallTargetName(expr.Node, src),
				line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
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
				line:    basetypes.SourceLineFromZeroBased(expr.StartLine),
				isWrite: cIsFieldExprWrite(expr.Node),
				argNode: m.Captures["field.arg"].Node,
				node:    expr.Node,
			})
		}
	})

	// Build a type environment and store it in the handler context for later stages.
	funcRanges := buildFuncRanges(em.Result)
	functionBodies := cBuildFunctionBodies(em.Root, em.Result)
	tenv := cBuildDeclarationContext(functionBodies, src)
	tenv.query = em.Result.LexicalIndex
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
	h.cEmitFieldAccess(hc.fieldExprs, hc.functionBodies, hc.tenv, em)
}

// cOwnerAtNode resolves a use to its enclosing function by AST byte range.
func cOwnerAtNode(bodies *functions.FunctionBodyIndex, use *tsitter.Node) string {
	if bodies == nil || use == nil {
		return ""
	}
	position := use.StartByte()
	for _, ownerID := range bodies.Order {
		body := bodies.ByID[ownerID].Body
		if body != nil && body.StartByte() <= position && position < body.EndByte() {
			return ownerID
		}
	}
	return ""
}

// ProcessFullValueFlow emits complex C value propagation.
func (h *CHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitCDataflow(em, src, cFlowFull, ctx)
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
	h.emitCDataflow(em, src, cFlowBase, ctx)
	materializeCBaseFacts(facts, em)
}

// cFunctionBodies returns the one-pass function body index for the current file.
func (h *CHandler) cFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return cBuildFunctionBodies(em.Root, em.Result)
}

// emitFunction emit function node
func (h *CHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := cDeclaratorName(m.Captures["func.declarator"].Node, src)
	if name == "" {
		return
	}
	def := m.Captures["func.def"]
	if !em.TryAdd(cDeclarationKey(cDeclaratorIdentifier(m.Captures["func.declarator"].Node)) + "func") {
		return
	}
	meta := map[string]any{basetypes.MetaSignature: extractCSignature(def.Node, src), basetypes.MetaVisibility: cFunctionVisibility(def.Node, src)}
	stampCFunctionShape(def.Node, src, meta)
	cStampDeclaration(meta, cDeclaratorIdentifier(m.Captures["func.declarator"].Node))
	nodeAuto142 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: cPosition(cDeclaratorIdentifier(m.Captures["func.declarator"].Node)).Line, StartCol: cPosition(cDeclaratorIdentifier(m.Captures["func.declarator"].Node)).Column, EndLine: basetypes.SourceLineFromTreeSitterRow(def.Node.EndPoint().Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(def.Node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: cCallableArgCount(def.Node, src)})
	em.Result.AddNode(nodeAuto142)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto142.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto142.ID
	h.emitCFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

// emitPrototype emit function prototype node
func (h *CHandler) emitPrototype(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	declarator := m.Captures["proto.declarator"].Node
	if !clexical.DeclaratorIsFunction(declarator) {
		return
	}
	if cFindParameterList(declarator) == nil {
		return
	}
	name := cDeclaratorName(declarator, src)
	if name == "" {
		return
	}
	def := m.Captures["proto.def"]
	if !em.TryAdd(cDeclarationKey(cDeclaratorIdentifier(m.Captures["proto.declarator"].Node)) + "proto") {
		return
	}
	meta := map[string]any{
		basetypes.MetaSignature:  extractCSignature(def.Node, src),
		basetypes.MetaPrototype:  true,
		basetypes.MetaVisibility: cFunctionVisibility(def.Node, src),
	}
	cStampDeclaration(meta, cDeclaratorIdentifier(declarator))
	nodeAuto157 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindFunction, Name: name, StartLine: cPosition(cDeclaratorIdentifier(declarator)).Line, StartCol: cPosition(cDeclaratorIdentifier(declarator)).Column, EndLine: basetypes.SourceLineFromTreeSitterRow(def.Node.EndPoint().Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(def.Node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: cCallableArgCount(def.Node, src)})
	em.Result.AddNode(nodeAuto157)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto157.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto157.ID
	h.emitCFunctionShapeSubGraph(id, def.Node, src, em, basetypes.SourceLineFromZeroBased(def.StartLine))
}

// emitKindType emit type node, return type node ID
func (h *CHandler) emitKindType(m prequery.QueryResult, prefix string, em *tsemitter.NodeEmitter, src []byte) string {
	name := m.Captures[prefix+".name"].Text
	def := m.Captures[prefix+".def"]
	if !em.TryAdd(prefix + ":" + cDeclarationKey(m.Captures[prefix+".name"].Node)) {
		return ""
	}
	meta := map[string]any{}
	if prefix == "typedef" {
		meta = map[string]any{basetypes.MetaTypeAlias: true}
		if target := cTypedefUnderlyingType(def.Node, name, src); target != "" {
			meta[basetypes.MetaFieldType] = target
		}
	}
	cStampDeclaration(meta, m.Captures[prefix+".name"].Node)
	nodeAuto168 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: cPosition(m.Captures[prefix+".name"].Node).Line, StartCol: cPosition(m.Captures[prefix+".name"].Node).Column, EndLine: basetypes.SourceLineFromTreeSitterRow(def.Node.EndPoint().Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(def.Node.EndPoint().Column), TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto168)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto168.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	if prefix == "typedef" {
		if target := cTypedefUnderlyingType(def.Node, name, src); target != "" {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageC, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: nodeAuto168.ID, To: toNode, Kind: basetypes.EdgeAliases, Line: basetypes.SourceLineFromZeroBased(def.StartLine), Origin: basetypes.OriginASTInferred})

			em.Result.AddEdge(edge)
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
	nodeAuto179 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindType, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto179)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto179.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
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
	line := basetypes.SourceLineFromZeroBased(pathCap.StartLine)
	importSource := cIncludeSource(importType)
	includePath, importSource = em.ApplyImportContext(includePath, importSource)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: includePath, ImportPath: includePath, LocalName: includePath,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageC, includePath, "", basetypes.ImportBindingKindInclude),
		StartLine: line, StartCol: pathCap.StartCol,
		BindingKind:      basetypes.ImportBindingKindInclude,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
	})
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
	nodeAuto232 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindMacro, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto232)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto232.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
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
	nodeAuto246 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: kind, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), StartCol: def.StartCol, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine), EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto246)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto246.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	id := nodeAuto246.ID
	// Persist constant values ​​to ConstValues
	if kind == basetypes.KindConstant {
		if v, ok := cConstLiteralValue(def.Node, src); ok {
			constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(constValue)
		}
	}
}
