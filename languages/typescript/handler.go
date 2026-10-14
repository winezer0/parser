package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/languages/langutils/functions"
	langjsts "github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/languages/langutils/packages"
	langreactnative "github.com/winezer0/parser/languages/langutils/reactnative"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/tsx"
	"github.com/winezer0/parser/tsitter/typescript"
)

// tsHandlerContext extraction state shared across methods
type tsHandlerContext struct {
	calls            []deferredCall
	classCarries     []classCarry
	vars             []deferredVar
	tenv             typeEnv
	imports          map[string]string
	arrowNames       map[string]bool
	annotationSeen   map[string]bool
	functionBodies   *functions.FunctionBodyIndex
	closureSyntaxIDs map[uint32]string
	receiverTypes    *tsCallTypeIndex
}

const tsCtxKey = "tsHandlerContext"

type tsExtractState struct {
	calls          []deferredCall
	classCarries   []classCarry
	vars           []deferredVar
	tenv           typeEnv
	imports        map[string]string
	arrowNames     map[string]bool
	annotationSeen map[string]bool
}

// TSHandler TypeScript language NodeHandler implementation
// TSHandler implements NodeHandler, GrammarRouter, StructuralProcessor, BaseValueFlowProcessor, FullValueFlowProcessor, ClosureProcessor, CallProcessor, and FrameworkProcessor.
type TSHandler struct {
	tsQAll  *prequery.PreparedQuery
	tsxQAll *prequery.PreparedQuery
}

// NewTSHandler creates a TypeScript language handler with precompiled tree-sitter queries
func NewTSHandler() *TSHandler {
	tsLang := typescript.GetLanguage()
	tsxLang := tsx.GetLanguage()
	return &TSHandler{
		tsQAll:  prequery.MustPreparedQuery(tsQAll, tsLang),
		tsxQAll: prequery.MustPreparedQuery(tsQAll, tsxLang),
	}
}

// Close releases the TypeScript and TSX queries owned by the handler.
func (h *TSHandler) Close() error {
	if h != nil {
		if h.tsQAll != nil {
			h.tsQAll.Close()
		}
		if h.tsxQAll != nil {
			h.tsxQAll.Close()
		}
	}
	return nil
}

// Language returns the language name
func (h *TSHandler) Language() string { return basetypes.LanguageTypeScript }

// Extensions returns supported file extensions
func (h *TSHandler) Extensions() []string {
	return []string{".ts", ".tsx", ".mts", ".cts"}
}

// Grammar returns the tree-sitter grammar object
func (h *TSHandler) Grammar() *tsitter.Language { return typescript.GetLanguage() }

// GrammarFor multi-grammar routing: .tsx files use TSX grammar, others use TypeScript grammar
func (h *TSHandler) GrammarFor(filePath string) *tsitter.Language {
	if strings.HasSuffix(strings.ToLower(filePath), ".tsx") {
		return tsx.GetLanguage()
	}
	return typescript.GetLanguage()
}

// ExtractNodes extracts graph nodes and edges from TypeScript source files
func (h *TSHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)

	st := newTSExtractState()
	h.collectTSMatches(h.queryForFile(em.FilePath), src, em, st)
	langjsts.StampCallableExports(em.Root, src, em.Result.Nodes, false)
	h.walkTSClassCarries(src, em, st)
	functionBodies := functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "generator_function", "function_expression")
	repairTSFunctionBodies(em.Root, em.Result, functionBodies)

	ctx.Set(tsCtxKey, &tsHandlerContext{
		calls:          st.calls,
		classCarries:   st.classCarries,
		vars:           st.vars,
		tenv:           st.tenv,
		imports:        st.imports,
		arrowNames:     st.arrowNames,
		annotationSeen: st.annotationSeen,
		functionBodies: functionBodies,
	})
	h.indexTSClosureNodes(em, ctx, functionBodies)
}

func newTSExtractState() *tsExtractState {
	return &tsExtractState{
		tenv:           make(typeEnv),
		imports:        make(map[string]string),
		arrowNames:     make(map[string]bool),
		annotationSeen: make(map[string]bool),
	}
}

func (h *TSHandler) queryForFile(filePath string) *prequery.PreparedQuery {
	if strings.HasSuffix(strings.ToLower(filePath), ".tsx") {
		return h.tsxQAll
	}
	return h.tsQAll
}

func (h *TSHandler) collectTSMatches(qAll *prequery.PreparedQuery, src []byte, em *tsemitter.NodeEmitter, st *tsExtractState) {
	prequery.EachMatch(qAll, em.Root, src, func(m prequery.QueryResult) {
		if h.handleTSTopLevelMatch(m, em, src, st) {
			return
		}
		if h.handleTSImportMatch(m, em, src, st) {
			return
		}
		if h.handleTSMemberMatch(m, em, src, st) {
			return
		}
		if handleTSCallMatch(m, st) {
			return
		}
		handleTSTypeEnvMatch(m, st)
	})
}

func (h *TSHandler) handleTSTopLevelMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, st *tsExtractState) bool {
	switch {
	case m.Captures["func.def"] != nil:
		h.emitFunction(m, em, src)
	case m.Captures["arrow.def"] != nil:
		if name := h.emitArrow(m, em, src); name != "" {
			st.arrowNames[name] = true
		}
	case m.Captures["objfn.def"] != nil:
		h.emitArrowField(m, em, src)
	case m.Captures["class.def"] != nil:
		h.emitTSClassMatch(m, em, src, st)
	case m.Captures["iface.def"] != nil:
		h.emitInterface(m, em, src)
	case m.Captures["type.def"] != nil:
		h.emitTypeAlias(m, em, src)
	case m.Captures["enum.def"] != nil:
		h.emitEnum(m, em, src)
	default:
		return false
	}
	return true
}

func (h *TSHandler) emitTSClassMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, st *tsExtractState) {
	className := m.Captures["class.name"].Text
	classID := h.emitClass(m, em, src)
	def := m.Captures["class.def"]
	if def.Node == nil || classID == "" {
		return
	}
	st.classCarries = append(st.classCarries, classCarry{node: def.Node, id: classID, name: className})
	h.emitTSAnnotationEdges(classDecorators(def.Node), classID, em, src, st.annotationSeen)
}

func (h *TSHandler) handleTSImportMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, st *tsExtractState) bool {
	switch {
	case m.Captures["import.def"] != nil:
		h.emitImport(m, em, src, st.imports)
	case m.Captures["reexport.def"] != nil:
		h.emitReExport(m, em, src)
	case m.Captures["dynamic_import.def"] != nil:
		h.emitDynamicImport(m, em, src)
	default:
		return false
	}
	return true
}

func (h *TSHandler) handleTSMemberMatch(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, st *tsExtractState) bool {
	switch {
	case m.Captures["method.def"] != nil:
		methodID := h.emitMethod(m, em, src)
		if methodID != "" && m.Captures["method.def"].Node != nil {
			h.emitTSMethodAnnotationEdges(m.Captures["method.def"].Node, methodID, em, src, st.annotationSeen)
		}
	case m.Captures["prop.def"] != nil:
		h.emitClassProperty(m, em, src)
	case m.Captures["idx.def"] != nil:
		h.emitClassIndexSignature(m, em, src)
	case m.Captures["param_prop.def"] != nil:
		h.emitConstructorParamProp(m, em, src)
	case m.Captures["iface_field.def"] != nil:
		h.emitInterfaceProperty(m, em, src)
	default:
		return false
	}
	return true
}

func handleTSCallMatch(m prequery.QueryResult, st *tsExtractState) bool {
	switch {
	case m.Captures["call.expr"] != nil:
		st.calls = append(st.calls, tsDeferredCall(m, "call", false, false))
	case m.Captures["new.expr"] != nil:
		st.calls = append(st.calls, tsDeferredCall(m, "new", true, false))
	case m.Captures["callm.expr"] != nil:
		st.calls = append(st.calls, tsDeferredCall(m, "callm", false, true))
	case m.Captures["callx.expr"] != nil:
		st.calls = append(st.calls, tsDynamicDeferredCall(m))
	default:
		return false
	}
	return true
}

func tsDynamicDeferredCall(m prequery.QueryResult) deferredCall {
	expr := m.Captures["callx.expr"]
	return deferredCall{
		key:       m.Captures["callx.key"].Text,
		receiver:  m.Captures["callx.receiver"].Text,
		line:      expr.StartLine + 1,
		isDynamic: true,
		expr:      expr.Node,
		argCount:  arity.CountFieldArguments(expr.Node, "arguments"),
	}
}

func tsDeferredCall(m prequery.QueryResult, prefix string, isNew, isMember bool) deferredCall {
	expr := m.Captures[prefix+".expr"]
	dc := deferredCall{
		line:     expr.StartLine + 1,
		isNew:    isNew,
		isMember: isMember,
		expr:     expr.Node,
		argCount: arity.CountFieldArguments(expr.Node, "arguments"),
	}
	if isMember {
		dc.method = m.Captures[prefix+".method"].Text
		dc.receiver = m.Captures[prefix+".receiver"].Text
		return dc
	}
	dc.name = m.Captures[prefix+".name"].Text
	return dc
}

func handleTSTypeEnvMatch(m prequery.QueryResult, st *tsExtractState) bool {
	switch {
	case m.Captures["tvar.def"] != nil:
		name := m.Captures["tvar.name"].Text
		if tn := normalizeTypeName(m.Captures["tvar.type"].Text); tn != "" {
			st.tenv[name] = tn
		}
	case m.Captures["var.def"] != nil:
		def := m.Captures["var.def"]
		st.vars = append(st.vars, deferredVar{
			name:    m.Captures["var.name"].Text,
			defNode: def.Node,
			startLn: def.StartLine,
			endLn:   def.EndLine,
		})
	default:
		return false
	}
	return true
}

func (h *TSHandler) walkTSClassCarries(src []byte, em *tsemitter.NodeEmitter, st *tsExtractState) {
	for _, cc := range st.classCarries {
		h.walkClassMembers(cc.node, src, cc.id, em, st.tenv)
		h.detectTypeScriptORMModel(cc.node, src, cc.id, cc.name, em)
	}
}

// ProcessStructuralFacts emits TypeScript field reads, writes, and reference facts.
func (h *TSHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if !ok {
		return
	}
	for k, v := range hc.tenv {
		ctx.TypeEnv[k] = v
	}
	for k, v := range hc.imports {
		ctx.Imports[k] = v
	}
	h.emitTSStructuralFieldFacts(src, em, ctx, false)
}

// ProcessFullValueFlow emits TypeScript complex value propagation.
func (h *TSHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	var candidates map[string]bool
	if ctx != nil {
		candidates = ctx.FullValueFlowCandidates
	}
	h.emitTSDataflow(em, src, tsFlowFull, facts, candidates, h.tsFunctionBodies(em, ctx), ctx)
}

// ProcessBaseValueFlow emits TypeScript bounded assignments, arguments, and returns.
func (h *TSHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	h.emitTSDataflow(em, src, tsFlowBase, facts, nil, h.tsFunctionBodies(em, ctx), ctx)
	materializeTSBaseFacts(facts, em)
}

// ProcessFramework emits TypeScript framework templates and Fabric component facts.
func (h *TSHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitTSFrameworkJSX(src, em, ctx)
	langframeworks.ApplyFrameworkTemplatePasses(src, em.FileID, basetypes.LanguageTypeScript, em)
	langreactnative.EmitFabricComponentNodes(src, em)
}

// ProcessClosures traverses function/method bodies to emit closure capture nodes and edges
func (h *TSHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	functionBodies := h.tsFunctionBodies(em, ctx)
	hc, _ := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey)
	if hc == nil {
		return
	}
	nodes := em.Result.Nodes
	if em.Result.FileFactIndex != nil {
		nodes = em.Result.FileFactIndex.Functions()
	}
	for _, n := range nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		if entry, ok := functionBodies.ByID[n.ID]; ok && entry.Body != nil {
			ownerID := n.ID
			if entry.Declaration.Type() == "arrow_function" {
				if closureID := hc.closureSyntaxIDs[entry.Declaration.StartByte()]; closureID != "" {
					ownerID = closureID
				}
			}
			h.emitTSClosureFacts(ownerID, entry.Body, src, em, hc.closureSyntaxIDs)
		}
	}
	// Arrow fields need the closure IDs materialized by this stage.
	h.emitTSClassFieldClosureFacts(src, em, hc.closureSyntaxIDs)
	h.emitTSStructuralFieldFacts(src, em, ctx, true)
}

// tsFunctionBodies returns the handler's one-pass function body index.
func (h *TSHandler) tsFunctionBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	if ctx != nil {
		if hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey); ok && hc != nil && hc.functionBodies != nil {
			return hc.functionBodies
		}
	}
	return functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "generator_function", "function_expression")
}

// ProcessRoutes P2 route registration detection: Express + NestJS + Fastify + Hapi
// Implements RouteProcessor interface
func (h *TSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.emitExpressRoutes(src, em)
	h.emitNestJSRoutes(index, src, em)
	h.emitFastifyRoutes(index, src, em)
	h.emitHapiRoutes(index, src, em)
	h.emitTRPCRoutes(index, src, em)
}
