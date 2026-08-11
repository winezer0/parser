package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
)

const (
	goStateKey      = "goState"
	goTenvKey       = "goTenv"
	goParamsKey     = "goParamsByFunc"
	goParamNamesKey = "goParamNamesByFunc"
	goImportsKey    = "goImports"
	goRecvNameKey   = "goRecvNameByID"
	goRecvTypeKey   = "goRecvTypeByID"
)

// GoHandler implements NodeHandler + APIFlowProcessor + ValueFlowProcessor + ClosureProcessor + CallProcessor
// + SQLProcessor + ConfigProcessor + ObservabilityProcessor + PubSubProcessor
// + FlagProcessor + RouteProcessor + WebSocketProcessor + FrameworkProcessor
// Encapsulates the complete node/edge extraction pipeline of Go language
type GoHandler struct {
	qAll           *prequery.PreparedQuery
	envHelperExtra map[string]bool
}

// NewGoHandler creates a new Go handler
func NewGoHandler() *GoHandler {
	return &GoHandler{
		qAll: prequery.MustPreparedQuery(qGoAll, golang.GetLanguage()),
	}
}

// SetEnvHelpers sets a whitelist of environment variable helper function names.
// Instead of the original delayed injection method through pipeline.Initializable.Init,
// The configuration is completed directly during the construction period, and the calling link is clear.
func (h *GoHandler) SetEnvHelpers(names []string) {
	if len(names) == 0 {
		h.envHelperExtra = nil
		return
	}
	m := make(map[string]bool, len(names))
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			m[strings.ToLower(n)] = true
		}
	}
	h.envHelperExtra = m
}

func (h *GoHandler) Language() string { return basetypes.LanguageGo }

// Extensions returns supported file extensions (implements NodeHandler interface)
func (h *GoHandler) Extensions() []string { return []string{".go"} }

// Grammar returns the tree-sitter grammar object (implements the NodeHandler interface)
func (h *GoHandler) Grammar() *tsitter.Language { return golang.GetLanguage() }

// ExtractNodes extracts the nodes of Go files (functions/methods/types/variables/constants, etc.)
// Implement NodeHandler interface, Pipeline is ready AST + Emitter + Ctx
func (h *GoHandler) ExtractNodes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	// Extract package name
	em.PkgName = langutils.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	imports := make(map[string]string)
	wfAlias := goWorkflowReceiverAlias(em.Root, src)
	tenv := make(typeEnv)
	paramsByFunc := map[string]typeEnv{}
	paramNamesByFunc := map[string]map[string]bool{}
	seenTypeName := map[string]bool{}

	state := &goQueryState{grpcStubVars: make(map[string]string)}
	h.walkGoQuery(h.qAll, src, em, seenTypeName, paramsByFunc, paramNamesByFunc, imports, tenv, wfAlias, state)

	// Build recvNameByID: method node ID -> receiver variable name
	recvNameByID := map[string]string{}
	recvTypeByID := map[string]string{}
	for _, n := range em.Result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Meta != nil {
			if rn, _ := n.Meta[basetypes.MetaRecvName].(string); rn != "" {
				recvNameByID[n.ID] = rn
			}
			if rt, _ := n.Meta[basetypes.MetaReceiver].(string); rt != "" {
				recvTypeByID[n.ID] = rt
			}
		}
	}

	// Store the required state for post-processing into ctx (all stored in pointer form, compatible with the GetTyped generic interface)
	ctx.Set(goParamsKey, &paramsByFunc)
	ctx.Set(goParamNamesKey, &paramNamesByFunc)
	ctx.Set(goImportsKey, &imports)
	ctx.Set(goTenvKey, &tenv)
	ctx.Set(goStateKey, state) // *goQueryState is already a pointer
	ctx.Set(goRecvNameKey, &recvNameByID)
	ctx.Set(goRecvTypeKey, &recvTypeByID)

	// PkgName/QualName post-processing has been unified by ExtractPipeline.Run() to be executed after P2
}

// ProcessAPIFlow emits API-adjacent observations without running value propagation.
func (h *GoHandler) ProcessAPIFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoStringEvents(state.stringEvents, func(line int) string {
		return langutils.FindEnclosingFunc(funcRanges, line)
	}, em)
}

// ProcessValueFlow emits references, writes and intra-file value propagation edges.
func (h *GoHandler) ProcessValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenvPtr, _ := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, _ := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	paramNamesByFuncPtr, _ := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	tenv, paramsByFunc, paramNamesByFunc, imports := *tenvPtr, *paramsByFuncPtr, *paramNamesByFuncPtr, *importsPtr

	funcRanges := langutils.BuildFuncRanges(em.Result)

	h.emitGoInstantiates(state.instantiates, funcRanges, em.FilePath, em)
	h.emitGoTypeRefs(state.typeRefs, funcRanges, em.FilePath, em)
	h.emitGoValueSels(state.valueSels, goValueSelContext{
		funcRanges:   funcRanges,
		tenv:         tenv,
		paramsByFunc: paramsByFunc,
		imports:      imports,
		filePath:     em.FilePath,
	}, em)
	h.emitGoValueIdents(state.valueIdents, funcRanges, em.FilePath, em)
	h.emitGoWrites(state.writes, funcRanges, tenv, paramsByFunc, em.FilePath, em)

	// data flow analysis
	h.emitGoFuncDataflows(em.Result, src, paramNamesByFunc, imports, em, goFlowAll)

	// Function value reference candidate scan
	langutils.CaptureFnValueCandidates(em.Result, em.Root, em.FilePath, src, em.Context)
	// value reference candidate scan
	langutils.CaptureValueRefCandidates(em.Result, em.Root, em.FilePath, src, em.Context)
}

// ProcessReturnsTo emits call return binding edges without full value propagation.
func (h *GoHandler) ProcessReturnsTo(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, _ := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, em, goFlowReturnsTo)
}

// emitGoInstantiates emit type instantiated edge
func (h *GoHandler) emitGoInstantiates(instantiates []goDeferredTypeRef, funcRanges []langutils.FuncRange, filePath string, em *tsemitter.NodeEmitter) {
	for _, r := range instantiates {
		callerID := langutils.FindEnclosingFunc(funcRanges, r.line)
		if callerID == "" {
			callerID = em.FileID
		}
		h.emitInstantiatesEdge(callerID, r.typeName, r.pkg, filePath, r.line, em)
	}
}

// emitGoTypeRefs emit type reference edge
func (h *GoHandler) emitGoTypeRefs(typeRefs []goDeferredTypeRef, funcRanges []langutils.FuncRange, filePath string, em *tsemitter.NodeEmitter) {
	for _, r := range typeRefs {
		callerID := langutils.FindEnclosingFunc(funcRanges, r.line)
		if callerID == "" {
			callerID = em.FileID
		}
		h.emitTypeRefEdge(callerID, r.typeName, r.pkg, filePath, r.line, r.kind, em)
	}
}

type goValueSelContext struct {
	funcRanges   []langutils.FuncRange
	tenv         typeEnv
	paramsByFunc map[string]typeEnv
	imports      map[string]string
	filePath     string
}

// emitGoValueSels emits value selector reference edges.
func (h *GoHandler) emitGoValueSels(valueSels []goDeferredValueSel, context goValueSelContext, em *tsemitter.NodeEmitter) {
	for _, v := range valueSels {
		callerID := langutils.FindEnclosingFunc(context.funcRanges, v.line)
		if callerID == "" {
			callerID = em.FileID
		}
		if importPath, ok := context.imports[v.receiver]; ok {
			h.emitGoImportedValueSel(callerID, v, importPath, em)
			continue
		}
		meta := map[string]any{}
		if recvType := resolveReceiverTypeWithParams(v.receiver, context.tenv, context.paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		}
		h.emitValueRefEdge(callerID, v.field, context.filePath, v.line, v.kind, meta, context.tenv, em)
	}
}

// emitGoImportedValueSel emits a qualified reference for an imported package selector.
func (h *GoHandler) emitGoImportedValueSel(callerID string, value goDeferredValueSel, importPath string, em *tsemitter.NodeEmitter) {
	toNode := basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       value.field,
		QualName:   value.receiver + "." + value.field,
		PkgName:    value.receiver,
		Language:   basetypes.LanguageGo,
		IsResolved: false,
	}
	edge := basetypes.MakeEdge(callerID, toNode, value.kind, em.FilePath, value.line)
	edge.Source = goImportSource(importPath)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
}

// emitGoValueIdents emit value identifier read edge
func (h *GoHandler) emitGoValueIdents(valueIdents []goDeferredValueIdent, funcRanges []langutils.FuncRange, filePath string, em *tsemitter.NodeEmitter) {
	for _, v := range valueIdents {
		if isGoBuiltinOrKeyword(v.name) {
			continue
		}
		callerID := langutils.FindEnclosingFunc(funcRanges, v.line)
		if callerID == "" {
			callerID = em.FileID
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: v.name, Language: basetypes.LanguageGo, IsResolved: false}
		for _, n := range em.Result.Nodes {
			if n.Kind == basetypes.KindFunction && n.Name == v.name && n.FilePath == filePath {
				toNode = basetypes.ToNode{ID: n.ID, IsResolved: true}
				break
			}
		}
		edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeReads, filePath, v.line)
		edge.Source = basetypes.SourceUnknown
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitGoWrites emit field write edge
func (h *GoHandler) emitGoWrites(writes []goDeferredValueSel, funcRanges []langutils.FuncRange, tenv typeEnv, paramsByFunc map[string]typeEnv, filePath string, em *tsemitter.NodeEmitter) {
	for _, w := range writes {
		callerID := langutils.FindEnclosingFunc(funcRanges, w.line)
		if callerID == "" {
			callerID = em.FileID
		}
		meta := map[string]any{}
		if recvType := resolveReceiverTypeWithParams(w.receiver, tenv, paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		}
		toNode := basetypes.ToNode{Name: w.field, NodeKind: basetypes.KindField}
		edge := basetypes.MakeEdgeWithMeta(callerID, toNode, w.kind, filePath, w.line, meta)
		edge.Source = basetypes.SourceLocal
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitGoFuncDataflows traverses function and method bodies for the requested dataflow mode.
func (h *GoHandler) emitGoFuncDataflows(result *basetypes.ExtractionResult, src []byte, paramNamesByFunc map[string]map[string]bool, imports map[string]string, em *tsemitter.NodeEmitter, mode goFlowMode) {
	filePath := em.FilePath
	root := em.Root
	topLevelFuncs := make(map[string]struct{})
	paramIDsByFunc := buildGoParamIDsByFunc(result, filePath)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.FilePath == filePath {
			topLevelFuncs[n.Name] = struct{}{}
		}
	}
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != filePath {
			continue
		}
		body := goFuncBodyForNode(n, root, src)
		if body == nil {
			continue
		}
		paramsByName := make(map[string][]string)
		if paramNames, ok := paramNamesByFunc[n.ID]; ok {
			for name := range paramNames {
				paramsByName[name] = paramIDsByFunc[n.ID][name]
			}
		}
		h.emitGoDataflow(n.ID, n.StartLine, body, paramsByName, imports, topLevelFuncs, src, em, mode)
	}
}

// ProcessClosures closure capture post-processing: emit closure nodes, spawns edges, captures edges, and rewrite ORM table name coverage
// Implement the ClosureProcessor interface
func (h *GoHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	imports := *importsPtr
	for _, n := range em.Result.Nodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		body := goFuncBodyForNode(n, em.Root, src)
		if body == nil {
			continue
		}
		h.emitGoClosureNodes(n.ID, n.Name, n.StartLine, body, src, em, imports)
	}

	h.rewireORMTableNameOverrides(em.Root, src, em)
}

// ProcessFramework framework semantic detection (P2): Gin middleware chain
// Implement the FrameworkProcessor interface
func (h *GoHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineGinMiddleware(src, em)
}

// ProcessCalls call side emission: function call side, gRPC stubs
// Implement the CallProcessor interface
func (h *GoHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenvPtr, _ := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, _ := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	paramNamesByFuncPtr, _ := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	recvNameByIDPtr, _ := basetypes.GetTyped[map[string]string](ctx, goRecvNameKey)
	tenv, paramsByFunc, paramNamesByFunc, imports, recvNameByID := *tenvPtr, *paramsByFuncPtr, *paramNamesByFuncPtr, *importsPtr, *recvNameByIDPtr

	funcRanges := langutils.BuildFuncRanges(em.Result)
	lookupRecvType := func(callerID, name string) (string, bool) {
		if callerID != "" {
			if scope, ok := paramsByFunc[callerID]; ok {
				if t, ok := scope[name]; ok {
					return t, true
				}
			}
		}
		t, ok := tenv[name]
		return t, ok
	}
	for _, c := range state.calls {
		callerID := langutils.FindEnclosingFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		if svc, ok := goGRPCStubService(c, state.grpcStubVars); ok {
			toNode := basetypes.ToNode{
				Name: c.method, PkgName: svc,
				NodeKind: basetypes.KindMethod,
				ArgCount: langutils.CountFieldNamedChildren(c.callNode, "arguments"),
			}
			edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
			edge.Source = basetypes.SourceImport
			edge.Via = basetypes.ViaGRPCStub
			edge.Meta = map[string]any{basetypes.MetaGRPCService: svc, basetypes.MetaGRPCMethod: c.method}
			h.stampGoReturnUsage(edge, c, callerID, src, paramNamesByFunc)
			em.Result.AddEdge(em.PrepareEdge(edge))
			continue
		}
		h.emitGoCallEdgeWithTempAdvanced(c, callerID, imports, tenv, paramsByFunc, src, paramNamesByFunc, recvNameByID, lookupRecvType, em)
	}
}

// ProcessSQL SQL Query Detection + SQL Call Site
// Implement the SQLProcessor interface
func (h *GoHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	importsPtr, _ := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	imports := *importsPtr
	funcRanges := langutils.BuildFuncRanges(em.Result)
	dialect := inferGoSQLDialect(imports)
	h.emitGoSQLEvents(state.sqlEvents, dialect,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
	h.emitGoSQLCallsiteEdges(src,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}

// ProcessRoutes Gin route registration detection
// Implement the RouteProcessor interface
func (h *GoHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, _ := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoGinRoutes(state.ginEvents,
		func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }, em)
}
