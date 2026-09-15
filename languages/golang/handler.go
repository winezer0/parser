package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/packages"
	"github.com/winezer0/parser/modelutils/callable"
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
	goBodiesKey     = "goFunctionBodies"
)

// GoHandler implements NodeHandler, BaseValueFlowProcessor, FullValueFlowProcessor, ClosureProcessor, and CallProcessor.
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

// Close releases the queries owned by the Go handler.
func (h *GoHandler) Close() error {
	if h != nil && h.qAll != nil {
		h.qAll.Close()
	}
	return nil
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
	em.PkgName = packages.DerivePackageName(em.FilePath, em.Language, em.Root, src)
	imports := make(map[string]string)
	collectGoImportAliases(em.Root, src, em, imports)
	wfAlias := goWorkflowReceiverAlias(em.Root, src)
	tenv := make(typeEnv)
	paramsByFunc := map[string]typeEnv{}
	paramNamesByFunc := map[string]map[string]bool{}
	seenTypeName := map[string]bool{}

	state := &goQueryState{grpcStubVars: make(map[string]string)}
	h.walkGoQuery(h.qAll, src, em, seenTypeName, paramsByFunc, paramNamesByFunc, imports, tenv, wfAlias, state)
	collectGoRangeTypes(em.Root, src, tenv)
	functionBodies := functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_declaration", "method_declaration")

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
	ctx.Set(goBodiesKey, functionBodies)

	// PkgName/QualName post-processing has been unified by ExtractPipeline.Run() to be executed after P2
}

// emitGoInstantiates emit type instantiated edge
func (h *GoHandler) emitGoInstantiates(instantiates []goDeferredTypeRef, funcRangeIndex *basetypes.FuncRangeIndex, filePath string, em *tsemitter.NodeEmitter) {
	for _, r := range instantiates {
		callerID := funcRangeIndex.FindEnclosingFunc(r.line)
		if callerID == "" {
			// A package-level composite literal without a variable/function owner has
			// no valid source endpoint for an instantiates edge. Do not attach it to
			// the file node: the edge contract only permits semantic owners.
			continue
		}
		h.emitInstantiatesEdge(callerID, r.typeName, r.pkg, filePath, r.line, em)
	}
}

// emitGoTypeRefs emit type reference edge
func (h *GoHandler) emitGoTypeRefs(typeRefs []goDeferredTypeRef, funcRangeIndex *basetypes.FuncRangeIndex, filePath string, imports map[string]string, packageName string, em *tsemitter.NodeEmitter) {
	for _, r := range typeRefs {
		callerID := funcRangeIndex.FindEnclosingFunc(r.line)
		if callerID == "" {
			callerID = em.FileID
		}
		pkg := r.pkg
		if importPath := imports[pkg]; importPath != "" {
			pkg = importPath
		}
		if pkg == "" && !isGoBuiltinOrKeyword(r.typeName) {
			pkg = packageName
		}
		h.emitTypeRefEdge(callerID, r.typeName, pkg, filePath, r.line, r.kind, em)
	}
}

type goValueSelContext struct {
	funcRangeIndex *basetypes.FuncRangeIndex
	tenv           typeEnv
	paramsByFunc   map[string]typeEnv
	imports        map[string]string
	filePath       string
}

// emitGoValueSels emits value selector reference edges.
func (h *GoHandler) emitGoValueSels(valueSels []goDeferredValueSel, context goValueSelContext, em *tsemitter.NodeEmitter) {
	for _, v := range valueSels {
		callerID := context.funcRangeIndex.FindEnclosingFunc(v.line)
		if callerID == "" {
			callerID = em.FileID
		}
		if importPath, ok := context.imports[v.receiver]; ok {
			h.emitGoImportedValueSel(callerID, v, importPath, em)
			continue
		}
		meta := map[string]any{}
		meta[basetypes.MetaReceiverPath] = v.receiver
		if recvType := resolveReceiverTypeWithParams(v.receiver, context.tenv, context.paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		} else if chain, ok := resolveGoValueReceiverChain(v.receiver, callerID, context); ok {
			meta[basetypes.MetaReceiverType] = chain.name
			meta[basetypes.MetaImportPath] = chain.packagePath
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
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: value.kind, Line: value.line, Classification: basetypes.ImportTargetClassification(goImportSource(importPath)), Origin: basetypes.OriginASTInferred})

	em.Result.AddEdge(edge)
}

// emitGoValueIdents emit value identifier read edge
func (h *GoHandler) emitGoValueIdents(valueIdents []goDeferredValueIdent, funcRangeIndex *basetypes.FuncRangeIndex, filePath string, em *tsemitter.NodeEmitter) {
	for _, v := range valueIdents {
		if isGoBuiltinOrKeyword(v.name) {
			continue
		}
		callerID := funcRangeIndex.FindEnclosingFunc(v.line)
		if callerID == "" {
			callerID = em.FileID
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: v.name, Language: basetypes.LanguageGo, IsResolved: false}
		functionCandidates := []*basetypes.Node(nil)
		if em.Result.FileFactIndex != nil {
			functionCandidates = em.Result.FileFactIndex.FunctionsNamed(v.name)
		} else {
			functionCandidates = em.Result.Nodes
		}
		for _, n := range functionCandidates {
			if n.Kind == basetypes.KindFunction && n.Name == v.name && n.FilePath == filePath {
				toNode = basetypes.ToNode{ID: n.ID, IsResolved: true}
				break
			}
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeReads, Line: v.line, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

		em.Result.AddEdge(edge)
	}
}

// emitGoWrites emit field write edge
func (h *GoHandler) emitGoWrites(writes []goDeferredValueSel, context goValueSelContext, em *tsemitter.NodeEmitter) {
	for _, w := range writes {
		callerID := context.funcRangeIndex.FindEnclosingFunc(w.line)
		if callerID == "" {
			callerID = em.FileID
		}
		meta := map[string]any{}
		meta[basetypes.MetaReceiverPath] = w.receiver
		if recvType := resolveReceiverTypeWithParams(w.receiver, context.tenv, context.paramsByFunc, callerID); recvType != "" {
			meta[basetypes.MetaReceiverType] = recvType
		} else if chain, ok := resolveGoValueReceiverChain(w.receiver, callerID, context); ok {
			meta[basetypes.MetaReceiverType] = chain.name
			meta[basetypes.MetaImportPath] = chain.packagePath
		}
		toNode := basetypes.ToNode{Name: w.field, NodeKind: basetypes.KindField}
		edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: w.kind, Line: w.line, Meta: meta, Classification: basetypes.TargetClassification{ModuleClass: basetypes.ModuleLocalProject}})

		em.Result.AddEdge(edge)
	}
}

// resolveGoValueReceiverChain resolves a selector path after seeding its base from the enclosing callable parameters.
func resolveGoValueReceiverChain(expression, callerID string, context goValueSelContext) (goChainType, bool) {
	if chain, ok := resolveGoStdlibChainType(expression, context.tenv, context.imports); ok {
		return chain, true
	}
	base := strings.SplitN(expression, ".", 2)[0]
	declared := resolveReceiverTypeWithParams(base, context.tenv, context.paramsByFunc, callerID)
	if declared == "" {
		return goChainType{}, false
	}
	env := make(typeEnv, len(context.tenv)+1)
	for name, typeName := range context.tenv {
		env[name] = typeName
	}
	env[base] = declared
	return resolveGoStdlibChainType(expression, env, context.imports)
}

// emitGoFuncDataflows traverses function and method bodies for the requested dataflow mode.
func (h *GoHandler) emitGoFuncDataflows(result *basetypes.ExtractionResult, src []byte, paramNamesByFunc map[string]map[string]bool, imports map[string]string, em *tsemitter.NodeEmitter, mode goFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	topLevelFuncs := make(map[string]struct{})
	paramIDsByFunc := buildGoParamIDsByFunc(result, filePath)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(result), "function_declaration", "method_declaration")
	}
	functionNodes := result.Nodes
	if result.FileFactIndex != nil {
		functionNodes = result.FileFactIndex.Functions()
	}
	for _, n := range functionNodes {
		if n.Kind == basetypes.KindFunction && n.FilePath == filePath {
			topLevelFuncs[n.Name] = struct{}{}
		}
	}
	for _, n := range functionNodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != filePath {
			continue
		}
		if mode == goFlowFull && len(candidates) > 0 && !goFullFlowCandidateSelected(n, candidates) {
			continue
		}
		entry, ok := functionBodies.ByID[n.ID]
		if !ok || entry.Body == nil {
			continue
		}
		paramsByName := make(map[string][]string)
		if paramNames, ok := paramNamesByFunc[n.ID]; ok {
			for name := range paramNames {
				paramsByName[name] = paramIDsByFunc[n.ID][name]
			}
		}
		h.emitGoDataflow(n.ID, entry.StartLine, entry.Body, paramsByName, imports, topLevelFuncs, src, em, mode, facts)
	}
}

func goFullFlowCandidateSelected(node *basetypes.Node, candidates map[string]bool) bool {
	if node == nil || len(candidates) == 0 {
		return false
	}
	if candidates[node.ID] {
		return true
	}
	identity := callable.CallableIdentity(node)
	return identity != "" && candidates[identity]
}

// ProcessClosures closure capture post-processing: emit closure nodes, spawns edges, captures edges, and rewrite ORM table name coverage
// Implement the ClosureProcessor interface
func (h *GoHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	importsPtr, ok := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !ok || importsPtr == nil {
		return
	}
	imports := *importsPtr
	functionBodies, _ := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(em.Root, basetypes.BuildFuncRangeIndex(em.Result), "function_declaration", "method_declaration")
	}
	functionNodes := em.Result.Nodes
	if em.Result.FileFactIndex != nil {
		functionNodes = em.Result.FileFactIndex.Functions()
	}
	for _, n := range functionNodes {
		if n.Kind != basetypes.KindFunction && n.Kind != basetypes.KindMethod {
			continue
		}
		if n.FilePath != em.FilePath {
			continue
		}
		entry, found := functionBodies.ByID[n.ID]
		if !found || entry.Body == nil {
			continue
		}
		h.emitGoClosureNodes(n.ID, n.Name, entry.StartLine, entry.Body, src, em, imports)
	}

	h.rewireORMTableNameOverrides(em.Root, src, em)
}

// ProcessFramework framework semantic detection (P2): Gin middleware chain
// Implement the FrameworkProcessor interface
func (h *GoHandler) ProcessFramework(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.mineGinMiddleware(src, em, ctx)
}

// ProcessCalls call side emission: function call side, gRPC stubs
// Implement the CallProcessor interface
func (h *GoHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, stateOK := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenvPtr, tenvOK := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, paramsOK := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	paramNamesByFuncPtr, paramNamesOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	recvNameByIDPtr, recvNameOK := basetypes.GetTyped[map[string]string](ctx, goRecvNameKey)
	if !stateOK || state == nil || !tenvOK || tenvPtr == nil || !paramsOK || paramsByFuncPtr == nil || !paramNamesOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil || !recvNameOK || recvNameByIDPtr == nil {
		return
	}
	tenv, paramsByFunc, paramNamesByFunc, imports, recvNameByID := *tenvPtr, *paramsByFuncPtr, *paramNamesByFuncPtr, *importsPtr, *recvNameByIDPtr

	funcRangeIndex := ctx.GetFuncRangeIndex()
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
		callerID := funcRangeIndex.FindEnclosingFunc(c.line)
		if callerID == "" {
			continue
		}
		if c.isSelector {
			if _, _, _, ok := detectGoFrameworkRoute(c.callNode, c.receiver, c.method, src, imports); ok {
				continue
			}
			if isGoGorillaRouteCall(c.receiver, c.method, src, imports) {
				continue
			}
		}
		if svc, ok := goGRPCStubService(c, state.grpcStubVars); ok {
			toNode := basetypes.ToNode{
				Name: c.method, PkgName: svc,
				NodeKind: basetypes.KindMethod,
				ArgCount: arity.CountFieldArguments(c.callNode, "arguments"),
			}
			spec := tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Vias: []string{basetypes.ViaGRPCStub}, Meta: map[string]any{basetypes.MetaGRPCService: svc, basetypes.MetaGRPCMethod: c.method}, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved, Evidence: basetypes.EvidenceExplicitImport}}
			h.stampGoReturnUsage(&spec, c, callerID, src, paramNamesByFunc)
			edge := em.Edge(spec)
			em.Result.AddEdge(edge)
			continue
		}
		if h.emitGoDynamicCallEdge(c, callerID, tenv, src, em) {
			continue
		}
		h.emitGoCallEdgeWithTempAdvanced(c, callerID, imports, tenv, paramsByFunc, src, paramNamesByFunc, recvNameByID, lookupRecvType, em)
	}
}
