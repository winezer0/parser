package golang

import (
	"maps"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/tsemitter"
)

// buildCallTarget builds a target ToNode based on the call type
func buildCallTarget(c goDeferredCall, imports map[string]string, scopeID, filePath string) basetypes.ToNode {
	startCol := 0
	if c.callNode != nil {
		startCol = basetypes.SourceColumnFromTreeSitterColumn(c.callNode.StartPoint().Column)
	}
	if !c.isSelector {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.callName, FilePath: filePath, StartLine: c.line, StartCol: startCol, ScopeID: scopeID, Language: basetypes.LanguageGo, IsResolved: false}
		toNode.ArgCount = arity.CountFieldArguments(c.callNode, "arguments")
		return toNode
	}
	if importPath, ok := imports[c.receiver]; ok {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.method, PkgName: importPath, FilePath: filePath, StartLine: c.line, StartCol: startCol, ScopeID: scopeID, Language: basetypes.LanguageGo, IsResolved: false}
		toNode.ArgCount = arity.CountFieldArguments(c.callNode, "arguments")
		return toNode
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, FilePath: filePath, StartLine: c.line, StartCol: startCol, ScopeID: scopeID, Language: basetypes.LanguageGo, IsResolved: false}
	toNode.Name = c.method
	toNode.ArgCount = arity.CountFieldArguments(c.callNode, "arguments")
	return toNode
}

// emitGoCallEdgeWithTempAdvanced emits a call edge, applying recv_self/recv_field, chain-type, return_usage, and Temporal metadata
func (h *GoHandler) emitGoCallEdgeWithTempAdvanced(
	c goDeferredCall, callerID string,
	imports map[string]string, tenv typeEnv,
	paramsByFunc map[string]typeEnv, src []byte,
	paramNamesByFunc map[string]map[string]bool,
	recvNameByID map[string]string,
	lookupRecvType func(callerID, name string) (string, bool),
	em *tsemitter.NodeEmitter,
) {
	ctx := goAdvancedCallCtx{
		callerID:         callerID,
		imports:          imports,
		tenv:             tenv,
		paramsByFunc:     paramsByFunc,
		src:              src,
		paramNamesByFunc: paramNamesByFunc,
		recvNameByID:     recvNameByID,
		lookupRecvType:   lookupRecvType,
		em:               em,
	}
	if h.emitGoTemporalWrapperIfNeeded(c, ctx) {
		return
	}
	spec := h.buildGoAdvancedCallSpec(c, ctx)
	em.Result.AddEdge(em.Edge(spec))
	h.emitGoSpawnEdgeIfNeeded(c, spec, em)
}

// goAdvancedCallCtx aggregates the advanced Go call edge emission context
type goAdvancedCallCtx struct {
	callerID         string
	imports          map[string]string
	tenv             typeEnv
	paramsByFunc     map[string]typeEnv
	src              []byte
	paramNamesByFunc map[string]map[string]bool
	recvNameByID     map[string]string
	lookupRecvType   func(callerID, name string) (string, bool)
	em               *tsemitter.NodeEmitter
}

// buildGoAdvancedCallSpec constructs one authoritative invocation specification and fills in non-Temporal-wrapper metadata
func (h *GoHandler) buildGoAdvancedCallSpec(c goDeferredCall, ctx goAdvancedCallCtx) tsemitter.EdgeSpec {
	imports := ctx.imports
	if c.isSelector && goImportAliasShadowedAt(c.callNode, ctx.em.Result.LexicalIndex, c.receiver) {
		imports = nil
	}
	toNode := buildCallTarget(c, imports, ctx.em.ScopeID(), ctx.em.FilePath)
	spec := tsemitter.EdgeSpec{From: ctx.callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Classification: goCallTargetClassification(c, imports)}
	stampGoImportCallCandidate(&spec, c, imports)
	applyGoReceiverName(&spec, c, imports)
	stampGoCallReceiverMode(&spec, c, ctx.em.Result.LexicalIndex, ctx.src)
	stampGoLiteralArguments(&spec, c, ctx.em.Result.LexicalIndex)
	stampGoArgumentTypes(&spec, c, ctx.tenv, ctx.src, ctx.em.Result.LexicalIndex)
	applyGoReceiverOwnership(&spec, c, ctx)
	applyGoReceiverType(&spec, c, ctx)
	if c.grpcRegService != "" {
		meta := ensureGoEdgeSpecMeta(&spec)
		meta[basetypes.MetaGRPCRegisterService] = c.grpcRegService
		if implementation := grpcRegisterImplName(c.grpcRegArgNode, ctx.src); implementation != "" {
			meta[basetypes.MetaGRPCRegisterImpl] = implementation
		}
	}
	// Return value usage classification
	h.stampGoReturnUsage(&spec, c, ctx.callerID, ctx.src, ctx.paramNamesByFunc)
	attachGoTemporalArgNamesForCaller(h, &spec, c, ctx)
	h.applyGoTemporalAdvancedMeta(&spec, c)
	return spec
}

// applyGoReceiverName preserves a local selector receiver for resolver-side value-flow binding.
// Imported package qualifiers are not object receivers and remain represented by import metadata.
func applyGoReceiverName(spec *tsemitter.EdgeSpec, c goDeferredCall, imports map[string]string) {
	if spec == nil || !c.isSelector || c.receiver == "" {
		return
	}
	meta := ensureGoEdgeSpecMeta(spec)
	meta[basetypes.MetaReceiverPath] = c.receiver
	root := c.receiver
	if dot := strings.IndexByte(root, '.'); dot > 0 {
		root = strings.TrimSpace(root[:dot])
	}
	if strings.ContainsAny(root, "()[]") {
		return
	}
	if _, imported := imports[root]; imported {
		meta[basetypes.MetaImportPath] = imports[root]
		return
	}
	meta[basetypes.MetaReceiver] = root
}

// applyGoReceiverOwnership marks whether the call acts on the current method receiver or its fields
func applyGoReceiverOwnership(spec *tsemitter.EdgeSpec, c goDeferredCall, ctx goAdvancedCallCtx) {
	// recv_self/recv_field attribution: determine if the call acts on the current method receiver
	recvName := ctx.recvNameByID[ctx.callerID]
	if recvName == "" || !c.isSelector {
		return
	}
	if c.receiver == recvName {
		ensureGoEdgeSpecMeta(spec)[basetypes.MetaRecvSelf] = true
		return
	}
	if f, ok := ownReceiverField(c.receiver, recvName); ok {
		ensureGoEdgeSpecMeta(spec)[basetypes.MetaRecvField] = f
	}
}

// goStdlibChainFactory resolves only an exact imported package alias followed
// by a catalogued standard-library factory, such as template.New(...). It
// deliberately does not infer from package names or similar paths.
func goStdlibChainFactory(receiver string, imports map[string]string) (stdlib.Factory, bool) {
	receiver = strings.TrimSpace(receiver)
	dot := strings.IndexByte(receiver, '.')
	if dot <= 0 || imports == nil {
		return stdlib.Factory{}, false
	}
	alias := strings.TrimSpace(receiver[:dot])
	importPath := imports[alias]
	if importPath == "" {
		return stdlib.Factory{}, false
	}
	remaining := receiver[dot+1:]
	if index := strings.IndexAny(remaining, "(."); index >= 0 {
		remaining = remaining[:index]
	}
	name := strings.TrimSpace(remaining)
	if name == "" {
		return stdlib.Factory{}, false
	}
	return stdlib.LookupFactoryReturn(basetypes.LanguageGo, importPath, name)
}

// composeGoCallTypeEnv merges file-level and function-level type environments
func composeGoCallTypeEnv(base, scope typeEnv) typeEnv {
	if len(scope) == 0 {
		return base
	}
	composed := make(typeEnv, len(base)+len(scope))
	for k, v := range base {
		composed[k] = v
	}
	for k, v := range scope {
		composed[k] = v
	}
	return composed
}

// attachGoTemporalArgNamesForCaller supplements argument name metadata for Temporal wrapper tracking
func attachGoTemporalArgNamesForCaller(h *GoHandler, spec *tsemitter.EdgeSpec, c goDeferredCall, ctx goAdvancedCallCtx) {
	// Call argument name metadata (for wrapper tracking)
	callerParams := ctx.paramNamesByFunc[ctx.callerID]
	if len(callerParams) > 0 {
		h.attachGoTemporalCallArgNames(spec, c, c.callNode, ctx.src, callerParams)
	}
}

// emitGoTemporalWrapperIfNeeded emits a Temporal wrapper edge; returns true if already emitted
func (h *GoHandler) emitGoTemporalWrapperIfNeeded(c goDeferredCall, ctx goAdvancedCallCtx) bool {
	// Temporal wrapper detection: if the dispatch name is a parameter of the current function, mark it as a wrapper
	if (c.tempKind != "activity" && c.tempKind != "workflow") || c.tempEnvDefault {
		return false
	}
	names, ok := ctx.paramNamesByFunc[ctx.callerID]
	if !ok || !names[c.tempName] {
		return false
	}
	h.markGoTemporalWrapper(ctx.em, ctx.callerID, c.tempKind, c.tempName)
	ctx.em.Result.AddEdge(buildGoTemporalWrapperEdge(c, ctx))
	return true
}

// buildGoTemporalWrapperEdge constructs a Temporal wrapper call edge
func buildGoTemporalWrapperEdge(c goDeferredCall, ctx goAdvancedCallCtx) *basetypes.Edge {
	// Wrapper edge: use the parameter name as temporal_name_param
	wrapperTarget := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.tempName, QualName: "temporal::" + c.tempKind, IsResolved: false}
	wrapperMeta := map[string]any{
		basetypes.MetaTemporalKind:      c.tempKind,
		basetypes.MetaTemporalName:      c.tempName,
		basetypes.MetaTemporalNameParam: c.tempName,
	}
	if c.tempLocal {
		wrapperMeta[basetypes.MetaTemporalLocal] = true
	}
	spec := tsemitter.EdgeSpec{
		From: ctx.callerID, To: wrapperTarget,
		Kind: basetypes.EdgeCalls, SourceFile: ctx.em.FilePath, Line: c.line, SourceNode: c.callNode,
		Vias: []string{basetypes.ViaTemporalStub}, Meta: wrapperMeta,
	}
	attachGoTemporalWrapperArgNames(&spec, c, ctx)
	return ctx.em.Edge(spec)
}

// attachGoTemporalWrapperArgNames supplements the call argument names on the Temporal wrapper edge
func attachGoTemporalWrapperArgNames(spec *tsemitter.EdgeSpec, c goDeferredCall, ctx goAdvancedCallCtx) {
	// Attach arg_names metadata to the wrapper edge
	callerParams, ok := ctx.paramNamesByFunc[ctx.callerID]
	if !ok || len(callerParams) == 0 {
		return
	}
	if names, ok := goTemporalCallArgNames(c.callNode, ctx.src, callerParams); ok {
		spec.Meta[basetypes.MetaArgNames] = names
		if c.isSelector {
			spec.Meta[basetypes.MetaCallee] = c.method
		} else if c.callName != "" {
			spec.Meta[basetypes.MetaCallee] = c.callName
		}
	}
}

// applyGoTemporalAdvancedMeta supplements Temporal metadata based on the matching branch
func (h *GoHandler) applyGoTemporalAdvancedMeta(spec *tsemitter.EdgeSpec, c goDeferredCall) {
	// Temporal metadata: only apply the matching branch
	if c.tempKind != "" && !strings.HasPrefix(c.tempKind, "register_") {
		h.applyGoTemporalDispatchMeta(spec, c)
	} else if c.tempRegisteredName != "" || strings.HasPrefix(c.tempKind, "register_") {
		h.applyGoTemporalRegisterMeta(spec, c)
	} else if c.tempHandlerKind != "" {
		h.applyGoTemporalHandlerMeta(spec, c)
	} else if c.tempOutKind != "" {
		h.applyGoTemporalSignalQueryMeta(spec, c)
	} else if c.tempStartName != "" {
		h.applyGoTemporalStartMeta(spec, c)
	}
}

// emitGoSpawnEdgeIfNeeded reuses the invocation target, arguments and exact occurrence for asynchronous execution.
func (h *GoHandler) emitGoSpawnEdgeIfNeeded(c goDeferredCall, spec tsemitter.EdgeSpec, em *tsemitter.NodeEmitter) {
	if !c.spawn || spec.From == em.FileID {
		return
	}
	spec.Kind = basetypes.EdgeSpawns
	spec.Meta = maps.Clone(spec.Meta)
	ensureGoEdgeSpecMeta(&spec)[basetypes.MetaMode] = basetypes.MetaModeGoroutine
	em.Result.AddEdge(em.Edge(spec))
}
