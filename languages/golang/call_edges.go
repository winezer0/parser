package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// emitGoCallEdge emits a function call edge (using ToNode)
// tenv is used to look up the receiver type and set receiver_type metadata
func (h *GoHandler) emitGoCallEdge(c goDeferredCall, callerID string, imports map[string]string, tenv typeEnv, em *tsemitter.NodeEmitter) {
	toNode := buildCallTarget(c, imports)
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
	edge.Source = goCallTargetSource(c, imports)

	// Set receiver_type metadata (type environment inference)
	if c.isSelector && tenv != nil {
		if recvType, ok := tenv[c.receiver]; ok {
			if edge.Meta == nil {
				edge.Meta = map[string]any{}
			}
			edge.Meta[basetypes.MetaReceiverType] = recvType
		}
	}

	em.Result.AddEdge(em.PrepareEdge(edge))

	if c.spawn {
		spawnToNode := h.resolveSpawnTarget(c, em.Result, tenv)
		spawnEdge := basetypes.MakeEdge(callerID, spawnToNode, basetypes.EdgeSpawns, em.FilePath, c.line)
		if !spawnToNode.IsResolved {
			spawnEdge.Source = basetypes.SourceUnknown
		}
		spawnEdge.Meta = map[string]any{basetypes.MetaMode: "goroutine"}
		em.Result.AddEdge(em.PrepareEdge(spawnEdge))
	}
}

// resolveSpawnTarget finds the real node ID registered in the graph for the goroutine spawn target function
// Prefers resolved function/method node IDs (unified format), avoids call-edge-style ToNode encoding
// tenv is used to resolve receiver variable name to type name
func (h *GoHandler) resolveSpawnTarget(c goDeferredCall, result *basetypes.ExtractionResult, tenv typeEnv) basetypes.ToNode {
	if !c.isSelector {
		// Plain call: go SimpleFunction()
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindFunction && n.Name == c.callName {
				return basetypes.ToNode{ID: n.ID, IsResolved: true}
			}
		}
		// Fallback to simple ToNode without ArgCount when not found
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.callName, Language: basetypes.LanguageGo, IsResolved: false}
	}
	// Resolve receiver type (if type environment is available)
	receiverType := c.receiver
	if tenv != nil && c.receiver != "" {
		if t, ok := tenv[c.receiver]; ok {
			receiverType = t
		}
	}
	// Selector call: go obj.Method()
	// BUG-004 fix: match by receiver type + method name to avoid incorrect binding of methods with the same name
	var candidates []*basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindMethod {
			continue
		}
		if n.Name != c.method {
			continue
		}
		// If receiver type info is available, require TypeName match
		if receiverType != "" && n.TypeName != "" {
			// Check if receiver type matches (supports pointer and non-pointer types)
			if n.TypeName == receiverType || n.TypeName == "*"+receiverType ||
				strings.TrimPrefix(n.TypeName, "*") == strings.TrimPrefix(receiverType, "*") {
				candidates = append(candidates, n)
			}
		} else {
			// When receiver info is unavailable, match by name
			candidates = append(candidates, n)
		}
	}
	// If a unique match is found, return the resolved node
	if len(candidates) == 1 {
		return basetypes.ToNode{ID: candidates[0].ID, IsResolved: true}
	}
	// When multiple matches or no match, return unresolved
	return basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, Language: basetypes.LanguageGo, IsResolved: false}
}

// buildCallTarget builds a target ToNode based on the call type
func buildCallTarget(c goDeferredCall, imports map[string]string) basetypes.ToNode {
	if !c.isSelector {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.callName, Language: basetypes.LanguageGo, IsResolved: false}
		toNode.ArgCount = langutils.CountFieldNamedChildren(c.callNode, "arguments")
		return toNode
	}
	if importPath, ok := imports[c.receiver]; ok {
		toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, PkgName: importPath, Language: basetypes.LanguageGo, IsResolved: true}
		toNode.Name = c.method
		toNode.ArgCount = langutils.CountFieldNamedChildren(c.callNode, "arguments")
		return toNode
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: c.method, Language: basetypes.LanguageGo, IsResolved: false}
	toNode.Name = c.method
	toNode.ArgCount = langutils.CountFieldNamedChildren(c.callNode, "arguments")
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
	edge := h.buildGoAdvancedCallEdge(c, ctx)
	if h.emitGoTemporalWrapperIfNeeded(c, ctx) {
		return
	}
	h.applyGoTemporalAdvancedMeta(edge, c)
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitGoSpawnEdgeIfNeeded(c, ctx)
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

// buildGoAdvancedCallEdge constructs an advanced call edge and fills in non-Temporal-wrapper metadata
func (h *GoHandler) buildGoAdvancedCallEdge(c goDeferredCall, ctx goAdvancedCallCtx) *basetypes.Edge {
	toNode := buildCallTarget(c, ctx.imports)
	edge := basetypes.MakeEdge(ctx.callerID, toNode, basetypes.EdgeCalls, ctx.em.FilePath, c.line)
	edge.Source = goCallTargetSource(c, ctx.imports)
	applyGoReceiverOwnership(edge, c, ctx)
	applyGoReceiverType(edge, c, ctx)
	applyGoStdlibReceiverTarget(edge, c, ctx)
	// Return value usage classification
	h.stampGoReturnUsage(edge, c, ctx.callerID, ctx.src, ctx.paramNamesByFunc)
	attachGoTemporalArgNamesForCaller(h, edge, c, ctx)
	return edge
}

// applyGoStdlibReceiverTarget upgrades a stdlib receiver method call to a resolved target.
func applyGoStdlibReceiverTarget(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	if edge == nil || !c.isSelector || c.method == "" {
		return
	}
	recvType, _ := ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType].(string)
	toNode, ok := goStdlibReceiverMethodToNode(recvType, c, ctx.imports)
	if !ok {
		return
	}
	edge.To = basetypes.ToNodeIDWithContext(toNode, ctx.em.Context)
	edge.Source = basetypes.SourceStd
	edge.Origin = basetypes.OriginASTResolved
}

// goStdlibReceiverMethodToNode constructs a stdlib receiver method target node.
func goStdlibReceiverMethodToNode(recvType string, c goDeferredCall, imports map[string]string) (basetypes.ToNode, bool) {
	alias, typeName := splitGoQualifiedType(recvType)
	if alias == "" || typeName == "" {
		return basetypes.ToNode{}, false
	}
	importPath := imports[alias]
	if !stdlib.IsStdLib(basetypes.LanguageGo, importPath) {
		return basetypes.ToNode{}, false
	}
	return basetypes.ToNode{
		NodeKind:   basetypes.KindMethod,
		Name:       c.method,
		Method:     c.method,
		PkgName:    importPath,
		TypeName:   typeName,
		Language:   basetypes.LanguageGo,
		ArgCount:   langutils.CountFieldNamedChildren(c.callNode, "arguments"),
		IsResolved: true,
	}, true
}

// applyGoReceiverOwnership marks whether the call acts on the current method receiver or its fields
func applyGoReceiverOwnership(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	// recv_self/recv_field attribution: determine if the call acts on the current method receiver
	recvName := ctx.recvNameByID[ctx.callerID]
	if recvName == "" || !c.isSelector {
		return
	}
	if c.receiver == recvName {
		edge.Meta = map[string]any{basetypes.MetaRecvSelf: true}
		return
	}
	if f, ok := ownReceiverField(c.receiver, recvName); ok {
		edge.Meta = map[string]any{basetypes.MetaRecvField: f}
	}
}

// applyGoReceiverType supplements receiver_type metadata for selector calls
func applyGoReceiverType(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	if !c.isSelector {
		return
	}
	if recvType, ok := ctx.lookupRecvType(ctx.callerID, c.receiver); ok {
		ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType] = recvType
		return
	}
	if !strings.Contains(c.receiver, ".") && !strings.Contains(c.receiver, "(") {
		return
	}
	// Chain type resolution fallback
	composed := composeGoCallTypeEnv(ctx.tenv, ctx.paramsByFunc[ctx.callerID])
	if chainType := langutils.ResolveChainType(c.receiver, composed, ctx.em.Result); chainType != "" {
		ensureGoEdgeMeta(edge)[basetypes.MetaReceiverType] = chainType
	}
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
func attachGoTemporalArgNamesForCaller(h *GoHandler, edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	// Call argument name metadata (for wrapper tracking)
	callerParams := ctx.paramNamesByFunc[ctx.callerID]
	if len(callerParams) > 0 {
		h.attachGoTemporalCallArgNames(edge, c, c.callNode, ctx.src, callerParams)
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
	ctx.em.Result.AddEdge(ctx.em.PrepareEdge(buildGoTemporalWrapperEdge(c, ctx)))
	return true
}

// buildGoTemporalWrapperEdge constructs a Temporal wrapper call edge
func buildGoTemporalWrapperEdge(c goDeferredCall, ctx goAdvancedCallCtx) *basetypes.Edge {
	// Wrapper edge: use the parameter name as temporal_name_param
	wrapperTarget := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: c.tempName, QualName: "temporal::" + c.tempKind, IsResolved: false}, ctx.em.Context)
	wrapperMeta := map[string]any{
		basetypes.MetaTemporalKind:      c.tempKind,
		basetypes.MetaTemporalName:      c.tempName,
		basetypes.MetaTemporalNameParam: c.tempName,
	}
	if c.tempLocal {
		wrapperMeta[basetypes.MetaTemporalLocal] = true
	}
	wrapperEdge := &basetypes.Edge{
		From: ctx.callerID, To: wrapperTarget,
		Kind: basetypes.EdgeCalls, SourceFile: ctx.em.FilePath, Line: c.line,
		Via:  basetypes.ViaTemporalStub,
		Meta: wrapperMeta,
	}
	attachGoTemporalWrapperArgNames(wrapperEdge, c, ctx)
	return wrapperEdge
}

// attachGoTemporalWrapperArgNames supplements the call argument names on the Temporal wrapper edge
func attachGoTemporalWrapperArgNames(edge *basetypes.Edge, c goDeferredCall, ctx goAdvancedCallCtx) {
	// Attach arg_names metadata to the wrapper edge
	callerParams, ok := ctx.paramNamesByFunc[ctx.callerID]
	if !ok || len(callerParams) == 0 {
		return
	}
	if names, ok := goTemporalCallArgNames(c.callNode, ctx.src, callerParams); ok {
		edge.Meta[basetypes.MetaArgNames] = names
		if c.isSelector {
			edge.Meta[basetypes.MetaCallee] = c.method
		} else if c.callName != "" {
			edge.Meta[basetypes.MetaCallee] = c.callName
		}
	}
}

// applyGoTemporalAdvancedMeta supplements Temporal metadata based on the matching branch
func (h *GoHandler) applyGoTemporalAdvancedMeta(edge *basetypes.Edge, c goDeferredCall) {
	// Temporal metadata: only apply the matching branch
	if c.tempKind != "" && !strings.HasPrefix(c.tempKind, "register_") {
		h.applyGoTemporalDispatchMeta(edge, c)
	} else if c.tempRegisteredName != "" || strings.HasPrefix(c.tempKind, "register_") {
		h.applyGoTemporalRegisterMeta(edge, c)
	} else if c.tempHandlerKind != "" {
		h.applyGoTemporalHandlerMeta(edge, c)
	} else if c.tempOutKind != "" {
		h.applyGoTemporalSignalQueryMeta(edge, c)
	} else if c.tempStartName != "" {
		h.applyGoTemporalStartMeta(edge, c)
	}
}

// emitGoSpawnEdgeIfNeeded emits a goroutine spawn edge on demand
func (h *GoHandler) emitGoSpawnEdgeIfNeeded(c goDeferredCall, ctx goAdvancedCallCtx) {
	if !c.spawn {
		return
	}
	spawnToNode := h.resolveSpawnTarget(c, ctx.em.Result, ctx.tenv)
	spawnEdge := basetypes.MakeEdge(ctx.callerID, spawnToNode, basetypes.EdgeSpawns, ctx.em.FilePath, c.line)
	if !spawnToNode.IsResolved {
		spawnEdge.Source = basetypes.SourceUnknown
	}
	spawnEdge.Meta = map[string]any{basetypes.MetaMode: "goroutine"}
	ctx.em.Result.AddEdge(ctx.em.PrepareEdge(spawnEdge))
}

// ensureGoEdgeMeta returns a writable edge metadata map
func ensureGoEdgeMeta(edge *basetypes.Edge) map[string]any {
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	return edge.Meta
}

// stampGoReturnUsage stamps the return value usage classification on the call edge
func (h *GoHandler) stampGoReturnUsage(
	edge *basetypes.Edge, c goDeferredCall,
	callerID string, src []byte,
	paramNamesByFunc map[string]map[string]bool,
) {
	if edge == nil || c.callNode == nil {
		return
	}
	usage := langutils.ClassifyReturnUsage(c.callNode, src, langutils.GoReturnUsageSpec)
	langutils.StampReturnUsage(edge, usage)
	_ = callerID
	_ = paramNamesByFunc
}

// emitGoCallEdgeWithTemp emits a call edge and applies Temporal metadata (legacy compatibility)
func (h *GoHandler) emitGoCallEdgeWithTemp(c goDeferredCall, callerID string, imports map[string]string, tenv typeEnv, em *tsemitter.NodeEmitter) {
	h.emitGoCallEdge(c, callerID, imports, tenv, em)
	if c.tempKind != "" && len(em.Result.Edges) > 0 {
		edge := em.Result.Edges[len(em.Result.Edges)-1]
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerID {
			h.applyGoTemporalDispatchMeta(edge, c)
			h.applyGoTemporalRegisterMeta(edge, c)
			h.applyGoTemporalHandlerMeta(edge, c)
			h.applyGoTemporalSignalQueryMeta(edge, c)
			h.applyGoTemporalStartMeta(edge, c)
		}
	}
}

func goCallTargetSource(c goDeferredCall, imports map[string]string) string {
	if !c.isSelector {
		return basetypes.SourceUnknown
	}
	if _, ok := imports[c.receiver]; ok {
		return basetypes.SourceImport
	}
	return basetypes.SourceUnknown
}
