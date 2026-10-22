package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/packages"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/java"
)

// javaHandlerContext holds extraction state shared across methods, generated in P0 phase, consumed in P2 phase
type javaHandlerContext struct {
	calls          []javaDeferredCall
	fieldAccesses  []javaDeferredFieldAccess
	funcRanges     *funcRange
	functionBodies javaFunctionBodyIndex
	closureBodies  []javaClosureBody
	closureIDs     map[uintptr]string
	tenv           typeEnv
	valueFields    map[string]string
}

const javaCtxKey = "javaHandlerContext"

type javaExtractState struct {
	annotationSeen map[string]bool
	ifaceMethods   map[string][]string
	importsByName  map[string]string
	rnModules      map[string]string
	calls          []javaDeferredCall
	varBuf         []javaDeferredVar
	fieldAccesses  []javaDeferredFieldAccess
}

// JavaHandler implements NodeHandler for Java language
// JavaHandler implements NodeHandler, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, FrameworkProcessor, ClosureProcessor, and CallProcessor.
type JavaHandler struct {
	qAll               *prequery.PreparedQuery
	javaInvokers       map[string]bool
	javaInvokerMethods map[string]bool
}

// NewJavaHandler creates a Java language handler with precompiled tree-sitter queries
func NewJavaHandler() *JavaHandler {
	lang := java.GetLanguage()
	return &JavaHandler{qAll: prequery.MustPreparedQuery(qJavaAll, lang)}
}

// Close releases the queries owned by the Java handler.
func (h *JavaHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
}

// Language returns the language name
func (h *JavaHandler) Language() string { return basetypes.LanguageJava }

// Extensions returns the supported file extensions
func (h *JavaHandler) Extensions() []string { return []string{".java"} }

// Grammar returns the tree-sitter grammar object
func (h *JavaHandler) Grammar() *tsitter.Language { return java.GetLanguage() }

// SetTemporalInvokers sets Temporal invoker configuration
func (h *JavaHandler) SetTemporalInvokers(invokers, methods []string) {
	h.javaInvokers = toLowerableSet(invokers, false)
	if len(methods) == 0 {
		h.javaInvokerMethods = nil
	} else {
		h.javaInvokerMethods = toLowerableSet(methods, false)
	}
}

// ExtractNodes extracts nodes, call edges, field reads/writes, and type environment from Java AST
func (h *JavaHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	st := newJavaExtractState(em, src)
	h.collectJavaMatches(src, em, st)
	applyJavaInterfaceMethods(em, st.ifaceMethods)
	tenv := buildJavaTypeEnv(st.varBuf, src)
	funcRanges := buildFuncRanges(em.Result)
	functionBodies := buildJavaFunctionBodyIndex(em.Root, em.Result)
	registry := newJavaClosureRegistry()
	for _, node := range em.Result.Nodes {
		if node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindFunction {
			if body := functionBodies[node.ID].body; body != nil {
				h.emitJavaClosureNodes(node.ID, body, src, em, registry)
			}
		}
	}
	h.emitJavaFabricManagers(em, src, st.rnModules)

	if em.PkgName != "" {
		stampScopePkg(em.Result, em.PkgName)
	}
	methodOwners := javaMethodASTOwners(em.Root, em.Result)
	ownerAt := func(node *tsitter.Node) string { return javaCallableOwner(node, methodOwners, registry.ids) }
	langreferences.CaptureValueRefCandidates(em, src, ownerAt)
	langreferences.CaptureFnValueCandidates(em, src, ownerAt)

	ctx.Set(javaCtxKey, &javaHandlerContext{
		calls:          st.calls,
		fieldAccesses:  st.fieldAccesses,
		funcRanges:     funcRanges,
		functionBodies: functionBodies,
		closureBodies:  registry.orderedBodies(),
		closureIDs:     registry.ids,
		tenv:           tenv,
		valueFields:    h.javaValueFields(st.varBuf, src),
	})
}

func newJavaExtractState(em *tsemitter.NodeEmitter, src []byte) *javaExtractState {
	return &javaExtractState{
		annotationSeen: make(map[string]bool),
		ifaceMethods:   make(map[string][]string),
		importsByName:  collectJavaImportMap(em.Root, src),
		rnModules:      extractJavaRNModuleNames(src),
	}
}

func (h *JavaHandler) collectJavaMatches(src []byte, em *tsemitter.NodeEmitter, st *javaExtractState) {
	prequery.EachMatch(h.qAll, em.Root, src, func(m prequery.QueryResult) {
		if h.handleJavaDefinitionMatch(m, em, src, st) {
			return
		}
		if h.handleJavaVariableOrImportMatch(m, em, src, st) {
			return
		}
		if h.handleJavaMethodCallMatch(m, src, st) {
			return
		}
		if h.handleJavaFieldAccessMatch(m, st) {
			return
		}
		h.handleJavaPlainCallMatch(m, src, st)
	})
}

func (h *JavaHandler) handleJavaDefinitionMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, st *javaExtractState) bool {
	switch {
	case m.Captures["class.def"] != nil:
		h.emitClass(m, em, src, st.annotationSeen, st.importsByName)
	case m.Captures["iface.def"] != nil:
		h.emitInterface(m, em, src, st.annotationSeen)
	case m.Captures["enum.def"] != nil:
		h.emitEnum(m, em, src, st.annotationSeen)
	case m.Captures["anon.def"] != nil:
		h.emitAnonymousClass(m, em, src)
	case m.Captures["method.def"] != nil:
		h.emitMethod(m, em, src, st.annotationSeen, st.ifaceMethods)
	case m.Captures["ctor.def"] != nil:
		h.emitConstructor(m, em, src, st.annotationSeen)
	case m.Captures["enum_member.def"] != nil:
		h.emitEnumMember(m, em, src)
	default:
		return false
	}
	return true
}

func (h *JavaHandler) handleJavaVariableOrImportMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, st *javaExtractState) bool {
	switch {
	case m.Captures["fvar.def"] != nil:
		h.emitField(m, em, src)
		st.varBuf = append(st.varBuf, javaVarFromCapture(m, "fvar", false))
	case m.Captures["lvar.def"] != nil:
		h.emitLocalVariable(m, em)
		st.varBuf = append(st.varBuf, javaVarFromCapture(m, "lvar", true))
	case m.Captures["import.def"] != nil:
		h.emitImport(m, em, src)
	default:
		return false
	}
	return true
}

func javaVarFromCapture(m prequery.QueryResult, prefix string, isLocal bool) javaDeferredVar {
	return javaDeferredVar{
		name:     m.Captures[prefix+".name"].Text,
		explicit: normalizeJavaTypeName(m.Captures[prefix+".type"].Text),
		defNode:  m.Captures[prefix+".def"].Node,
		isLocal:  isLocal,
	}
}

func (h *JavaHandler) handleJavaMethodCallMatch(m prequery.QueryResult, src []byte, st *javaExtractState) bool {
	if m.Captures["callm.expr"] == nil {
		return false
	}
	expr := m.Captures["callm.expr"]
	method := m.Captures["callm.method"].Text
	dc := javaDeferredCall{
		name:        method,
		receiver:    m.Captures["callm.receiver"].Text,
		line:        expr.StartLine + 1,
		isSelector:  true,
		returnUsage: returns.ClassifyReturnUsage(expr.Node, src, returns.JavaReturnUsageSpec),
		callNode:    expr.Node,
		argCount:    arity.CountFieldArguments(expr.Node, "arguments"),
	}
	if wf := javaTemporalStartWorkflowName(expr.Node, method, src); wf != "" {
		dc.tempStartWorkflow = wf
	}
	if sk, sn := javaTemporalSignalQuery(expr.Node, method, src); sk != "" {
		dc.tempSignalKind, dc.tempSignalName = sk, sn
	}
	st.calls = append(st.calls, dc)
	return true
}

func (h *JavaHandler) handleJavaFieldAccessMatch(m prequery.QueryResult, st *javaExtractState) bool {
	if m.Captures["fa.expr"] == nil {
		return false
	}
	expr := m.Captures["fa.expr"]
	st.fieldAccesses = append(st.fieldAccesses, javaDeferredFieldAccess{
		receiver: m.Captures["fa.object"].Text,
		field:    m.Captures["fa.field"].Text,
		line:     expr.StartLine + 1,
		faNode:   expr.Node,
	})
	return true
}

func (h *JavaHandler) handleJavaPlainCallMatch(m prequery.QueryResult, src []byte, st *javaExtractState) bool {
	if m.Captures["call.expr"] == nil {
		return false
	}
	expr := m.Captures["call.expr"]
	if expr.Node != nil && expr.Node.ChildByFieldName("object") != nil {
		return true
	}
	st.calls = append(st.calls, javaDeferredCall{
		name:        m.Captures["call.name"].Text,
		line:        expr.StartLine + 1,
		returnUsage: returns.ClassifyReturnUsage(expr.Node, src, returns.JavaReturnUsageSpec),
		callNode:    expr.Node,
		argCount:    arity.CountFieldArguments(expr.Node, "arguments"),
	})
	return true
}

func applyJavaInterfaceMethods(em *tsemitter.NodeEmitter, ifaceMethods map[string][]string) {
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindInterface {
			continue
		}
		if methods, ok := ifaceMethods[n.Name]; ok {
			if n.Meta == nil {
				n.Meta = make(map[string]any)
			}
			n.Meta[basetypes.MetaMethods] = methods
		}
	}
}

func (h *JavaHandler) javaValueFields(varBuf []javaDeferredVar, src []byte) map[string]string {
	if len(h.javaInvokers) == 0 {
		return nil
	}
	return javaCollectValueFields(varBuf, src)
}

func (h *JavaHandler) emitJavaFabricManagers(em *tsemitter.NodeEmitter, src []byte, rnModules map[string]string) {
	for _, fm := range extractJavaFabricManagers(src, rnModules) {
		h.emitJavaFabricManager(em, fm)
	}
}

func (h *JavaHandler) emitJavaFabricManager(em *tsemitter.NodeEmitter, fm javaFabricManager) {
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       "fabric:" + fm.component,
			NodeKind:   basetypes.KindType,
			StartLine:  fm.line,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaFabricComponent: fm.component, basetypes.MetaFabricNative: "java"}
	if len(fm.props) > 0 {
		meta[basetypes.MetaFabricProps] = fm.props
	}
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindType, Name: fm.component,
		FilePath: em.FilePath, StartLine: fm.line, EndLine: fm.line,
		Language: basetypes.LanguageJava, Meta: meta,
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: fm.line}))
}

// ProcessStructuralFacts emits Java field reads and writes from the P0 field-access stream.
func (h *JavaHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey)
	if !ok {
		return
	}
	h.newJavaFieldResolver(src, em, nil).emit(javaFieldAccessStream(em.Root, src, hc.fieldAccesses), false)
}

// ProcessFullValueFlow emits complex Java value propagation.
func (h *JavaHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	var candidates map[string]bool
	var closures []javaClosureBody
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
		candidates = ctx.FullValueFlowCandidates
		if hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey); ok && hc != nil {
			closures = hc.closureBodies
		}
	}
	h.emitJavaDataflow(src, em, javaFlowRun{mode: javaFlowFull, facts: facts, candidates: candidates, methods: h.javaFunctionBodies(em, ctx), closures: closures})
}

// ProcessBaseValueFlow emits bounded Java assignments, arguments, and returns.
func (h *JavaHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	var closures []javaClosureBody
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
		if hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey); ok && hc != nil {
			closures = hc.closureBodies
		}
	}
	h.emitJavaDataflow(src, em, javaFlowRun{mode: javaFlowBase, facts: facts, methods: h.javaFunctionBodies(em, ctx), closures: closures})
	materializeJavaBaseFacts(facts, em)
}

// ProcessFramework emits Spring configuration read detection edges
func (h *JavaHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineSpringConfigReads(src, em)
}

// ProcessClosures emits captures and field facts for P0-created Java closures.
func (h *JavaHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey); ok {
		h.emitJavaClosureCaptures(hc, src, em)
		h.newJavaFieldResolver(src, em, hc.closureIDs).emit(javaFieldAccessStream(em.Root, src, hc.fieldAccesses), true)
	}
}

// javaFunctionBodies returns the handler's one-pass body index and falls back for direct helper tests.
func (h *JavaHandler) javaFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) javaFunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[javaHandlerContext](ctx, javaCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return buildJavaFunctionBodyIndex(em.Root, em.Result)
}
