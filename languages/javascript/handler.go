package javascript

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/languages/langutils/functions"
	langjsts "github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/languages/langutils/packages"
	langreactnative "github.com/winezer0/parser/languages/langutils/reactnative"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/javascript"
)

// jsHandlerContext Fetch state shared across methods
type jsHandlerContext struct {
	calls              []jsDeferredCall
	vars               []jsDeferredVar
	typeIndex          *jsTypeIndex
	arrowNames         map[string]bool
	rnVars             map[string]string
	functionBodies     *functions.FunctionBodyIndex
	closureFunctionIDs map[string]string
	closureState       *jsClosureEmission
}

// jsExtractionState saves the intermediate state of the ExtractNodes stage
type jsExtractionState struct {
	calls      []jsDeferredCall
	vars       []jsDeferredVar
	arrowNames map[string]bool
	requires   []jsDeferredRequire
}

const jsCtxKey = "jsHandlerContext"

// JSHandler JavaScript language NodeHandler implementation
// JSHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, ClosureProcessor, CallProcessor, RouteProcessor, SQLProcessor, and FrameworkProcessor.
type JSHandler struct {
	qAll *prequery.PreparedQuery
}

// NewJSHandler creates JavaScript language handler and pre-compiles tree-sitter query
func NewJSHandler() *JSHandler {
	lang := javascript.GetLanguage()
	return &JSHandler{qAll: prequery.MustPreparedQuery(qJSAll, lang)}
}

// Close releases the queries owned by the JavaScript handler.
func (h *JSHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name
func (h *JSHandler) Language() string { return basetypes.LanguageJavaScript }

// Extensions returns supported file extensions
func (h *JSHandler) Extensions() []string {
	return []string{".js", ".jsx", ".mjs", ".cjs", ".xsjs", ".xsjslib"}
}

// Grammar returns the tree-sitter grammar object
func (h *JSHandler) Grammar() *tsitter.Language { return javascript.GetLanguage() }

// ExtractNodes extracts graph nodes and edges from JavaScript source files
func (h *JSHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	state := newJSExtractionState()
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		h.handleJSQueryMatch(m, state, em, src)
	})
	if err := h.emitVisibleRequires(state.requires, em, src); err != nil {
		ctx.ReportStageDiagnostic(basetypes.StageDiagnostic{Code: basetypes.DiagnosticExtractionFailed, Message: err.Error(), FilePath: em.FilePath})
		return
	}
	em.Result.LexicalSnapshot = langjsts.BuildLexicalSnapshot(em.Root, src, em.FilePath, em.Result.ImportBindingFacts)
	if err := lexical.Prepare(em.Result); err != nil {
		ctx.ReportStageDiagnostic(basetypes.StageDiagnostic{Code: basetypes.DiagnosticExtractionFailed, Message: err.Error(), FilePath: em.FilePath})
		return
	}
	h.emitJSTopLevelVars(state, em)
	langjsts.StampCallableExports(em.Root, src, em.Result.Nodes, true)
	functionBodies := jsBuildFunctionBodies(em)
	h.storeJSHandlerContext(state, src, ctx)
	if hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey); ok && hc != nil {
		hc.functionBodies = functionBodies
		hc.typeIndex = jsBuildTypeEnv(em.Root, src, em.Result.LexicalIndex)
		hc.closureState = h.jsIndexCallableClosures(src, em, functionBodies, hc.typeIndex)
		hc.closureFunctionIDs = hc.closureState.functionIDs
	}
}

// newJSExtractionState creates JavaScript extraction state
func newJSExtractionState() *jsExtractionState {
	return &jsExtractionState{arrowNames: make(map[string]bool)}
}

// handleJSQueryMatch dispatches JavaScript query capture results
func (h *JSHandler) handleJSQueryMatch(m prequery.QueryResult, state *jsExtractionState, em *tsemitter.NodeEmitter, src []byte) {
	switch {
	case m.Captures["func.def"] != nil:
		h.emitFunction(m, em, src)
	case m.Captures["arrow.def"] != nil:
		if name := h.emitArrow(m, em, src); name != "" {
			state.arrowNames[name] = true
		}
	case m.Captures["class.def"] != nil:
		h.emitJSClassMatch(m, em, src)
	case m.Captures["objfn.def"] != nil:
		h.emitArrowField(m, em, src)
	case m.Captures["objmethod.def"] != nil:
		h.emitObjectMethod(m, em, src)
		collectCallsInSubtree(m.Captures["objmethod.def"].Node, src, &state.calls)
	case m.Captures["method.def"] != nil:
		h.emitMethod(m, em, src)
	case m.Captures["classarrow.def"] != nil:
		h.emitClassArrowField(m, em, src)
		collectCallsInSubtree(m.Captures["classarrow.def"].Node, src, &state.calls)
	case m.Captures["anon_arrow.def"] != nil:
		h.emitAnonymousArrow(m, em, src)
		collectCallsInSubtree(m.Captures["anon_arrow.def"].Node, src, &state.calls)
	case m.Captures["anon_arrow_pair.def"] != nil:
		h.emitAnonymousArrowPair(m, em, src)
		collectCallsInSubtree(m.Captures["anon_arrow_pair.def"].Node, src, &state.calls)
	case m.Captures["import.def"] != nil:
		h.emitImport(m, em, src)
	case m.Captures["reexport.def"] != nil:
		h.emitReExport(m, em, src)
	case m.Captures["dynamic_import.def"] != nil:
		h.emitDynamicImport(m, em)
	case m.Captures["req.def"] != nil:
		if m.Captures["req.name"].Text == "require" {
			state.requires = append(state.requires, jsDeferredRequire{definition: m.Captures["req.def"].Node, path: *m.Captures["req.path"]})
		}
	case m.Captures["callm.expr"] != nil:
		state.calls = append(state.calls, jsMemberCallFromMatch(m))
	case m.Captures["callx.expr"] != nil:
		state.calls = append(state.calls, jsDynamicCallFromMatch(m))
	case m.Captures["call.expr"] != nil:
		state.calls = append(state.calls, jsPlainCallFromMatch(m))
	case m.Captures["new.expr"] != nil:
		state.calls = append(state.calls, jsNewCallFromMatch(m))
	case m.Captures["var.def"] != nil:
		state.vars = append(state.vars, jsVarFromMatch(m, "var"))
	case m.Captures["varDecl.def"] != nil:
		state.vars = append(state.vars, jsVarFromMatch(m, "varDecl"))
	}
}

// emitJSClassMatch emits class nodes and scans class fields
func (h *JSHandler) emitJSClassMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	classDef := m.Captures["class.def"]
	classID := h.emitClass(m, em, src)
	for i := 0; i < int(classDef.Node.NamedChildCount()); i++ {
		child := classDef.Node.NamedChild(i)
		if child != nil && child.Type() == "class_body" {
			h.walkClassBodyForFields(child, src, classID, m.Captures["class.name"].Text, em)
			break
		}
	}
}

// jsMemberCallFromMatch constructs member call delayed items
func jsMemberCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["callm.expr"]
	return jsDeferredCall{
		name:     m.Captures["callm.method"].Text,
		receiver: m.Captures["callm.receiver"].Text,
		line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
		isMember: true,
		expr:     expr.Node,
		argCount: jsCallArgCount(expr.Node),
	}
}

func jsDynamicCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["callx.expr"]
	return jsDeferredCall{
		key:       m.Captures["callx.key"].Text,
		receiver:  m.Captures["callx.receiver"].Text,
		line:      basetypes.SourceLineFromZeroBased(expr.StartLine),
		isDynamic: true,
		expr:      expr.Node,
		argCount:  jsCallArgCount(expr.Node),
	}
}

// jsPlainCallFromMatch constructs ordinary call delay items
func jsPlainCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["call.expr"]
	return jsDeferredCall{
		name:     m.Captures["call.name"].Text,
		line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
		expr:     expr.Node,
		argCount: jsCallArgCount(expr.Node),
	}
}

// jsNewCallFromMatch constructs new call delay item
func jsNewCallFromMatch(m prequery.QueryResult) jsDeferredCall {
	expr := m.Captures["new.expr"]
	return jsDeferredCall{
		name:     m.Captures["new.name"].Text,
		line:     basetypes.SourceLineFromZeroBased(expr.StartLine),
		isNew:    true,
		expr:     expr.Node,
		argCount: jsCallArgCount(expr.Node),
	}
}

// jsVarFromMatch constructs variable delay items
func jsVarFromMatch(m prequery.QueryResult, prefix string) jsDeferredVar {
	def := m.Captures[prefix+".def"]
	return jsDeferredVar{
		name:    m.Captures[prefix+".name"].Text,
		defNode: def.Node,
		line:    basetypes.SourceLineFromZeroBased(def.StartLine),
		endLine: basetypes.SourceLineFromZeroBased(def.EndLine),
	}
}

// emitJSTopLevelVars emits top-level variable nodes of non-arrow functions
func (h *JSHandler) emitJSTopLevelVars(state *jsExtractionState, em *tsemitter.NodeEmitter) {
	for _, v := range state.vars {
		if state.arrowNames[v.name] {
			continue
		}
		parent := v.defNode.Parent()
		if parent != nil && parent.Type() == "export_statement" {
			parent = parent.Parent()
		}
		if parent == nil || parent.Type() != "program" {
			continue
		}
		nodeAuto204 := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindVariable, Name: v.name, StartLine: v.line, StartCol: 0, EndLine: v.endLine, EndCol: 0, TypeName: "", Meta: nil, ArgCount: nil})
		em.Result.AddNode(nodeAuto204)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto204.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: v.line}))
	}
}

// storeJSHandlerContext saves the context needed for the JavaScript post-processing phase
func (h *JSHandler) storeJSHandlerContext(state *jsExtractionState, src []byte, ctx *basetypes.HandlerCtx) {
	rnVars := langreactnative.RNNativeModuleVars(src)
	ctx.Set(jsCtxKey, &jsHandlerContext{
		calls:      state.calls,
		vars:       state.vars,
		arrowNames: state.arrowNames,
		rnVars:     rnVars,
	})
}

// ProcessStructuralFacts emits JavaScript field reads, writes, and reference facts.
func (h *JSHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok {
		return
	}
	h.jsEmitPropertyAccesses(em, hc.functionBodies, hc.typeIndex)
}

// ProcessFullValueFlow emits JavaScript complex value propagation.
func (h *JSHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	var candidates map[string]bool
	if ctx != nil {
		candidates = ctx.FullValueFlowCandidates
	}
	h.emitJSDataflow(em, src, jsFlowFull, facts, candidates, h.jsFunctionBodies(em, ctx), ctx)
}

// ProcessBaseValueFlow emits JavaScript bounded assignments, arguments, and returns.
func (h *JSHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitJSDataflow(em, src, jsFlowBase, facts, nil, h.jsFunctionBodies(em, ctx), ctx)
	materializeJSBaseFacts(facts, em)
}

// ProcessFramework emits JavaScript framework templates, JSX rendering, and Fabric component facts.
func (h *JSHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.jsFunctionBodies(em, ctx)
	for _, n := range em.Result.FileFactIndex.Functions() {
		if entry, ok := functionBodies.ByID[n.ID]; ok && entry.Body != nil {
			h.emitJSXRenderEdges(n.ID, entry.Body, src, em.FilePath, em.Result, em)
		}
	}
	langframeworks.ApplyFrameworkTemplatePasses(src, em.FileID, basetypes.LanguageJavaScript, em)
	langreactnative.EmitFabricComponentNodes(src, em)
}

// ProcessClosures traverses the function/method body and emits closures to capture nodes and edges.
func (h *JSHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey)
	if !ok || hc == nil || hc.closureState == nil {
		return
	}
	state := hc.closureState
	em.RebindCallableParameters(hc.closureFunctionIDs)
	for _, id := range state.order {
		entry := state.entries[id]
		h.emitJSClosureCaptures(id, entry.expression, src, em)
		state.emitPropertyAccesses(entry.ownerID, id, entry.expression, entry.expression.Type() == "arrow_function")
	}
}

func jsClosureOwnerID(ctx *basetypes.HandlerCtx, ownerID string) string {
	if ctx == nil {
		return ownerID
	}
	if hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey); ok && hc != nil {
		if closureID := hc.closureFunctionIDs[ownerID]; closureID != "" {
			return closureID
		}
	}
	return ownerID
}

// jsFunctionBodies returns the handler's one-pass function body index.
func (h *JSHandler) jsFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return jsBuildFunctionBodies(em)
}
