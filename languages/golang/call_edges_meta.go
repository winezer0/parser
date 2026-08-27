package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ensureGoEdgeMeta returns a writable edge metadata map.
func ensureGoEdgeMeta(edge *basetypes.Edge) map[string]any {
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	return edge.Meta
}

// stampGoImportCallCandidate records import binding evidence for a Go selector call.
func stampGoImportCallCandidate(edge *basetypes.Edge, call goDeferredCall, imports map[string]string) {
	if edge == nil || !call.isSelector {
		return
	}
	importPath, ok := imports[call.receiver]
	if !ok || importPath == "" || call.method == "" {
		return
	}
	meta := ensureGoEdgeMeta(edge)
	meta[basetypes.MetaImportPath] = importPath
	meta[basetypes.MetaImportLocalName] = call.receiver
	meta[basetypes.MetaImportedName] = call.method
	meta[basetypes.MetaBindingOrigin] = basetypes.OriginASTResolved
	meta[basetypes.MetaResolverReason] = basetypes.ResolverReasonCrossFileOrDynamic
}

// stampGoReturnUsage stamps the return value usage classification on the call edge.
func (h *GoHandler) stampGoReturnUsage(edge *basetypes.Edge, c goDeferredCall, callerID string, src []byte, paramNamesByFunc map[string]map[string]bool) {
	if edge == nil || c.callNode == nil {
		return
	}
	usage := langutils.ClassifyReturnUsage(c.callNode, src, langutils.GoReturnUsageSpec)
	langutils.StampReturnUsage(edge, usage)
	_ = callerID
	_ = paramNamesByFunc
}

// emitGoCallEdgeWithTemp emits a call edge and applies Temporal metadata.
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

func goCallTargetClassification(c goDeferredCall, imports map[string]string) basetypes.TargetClassification {
	if !c.isSelector {
		return basetypes.UnresolvedTargetClassification()
	}
	if _, ok := imports[c.receiver]; ok {
		return basetypes.ImportTargetClassification(basetypes.ModuleUnknown)
	}
	return basetypes.UnresolvedTargetClassification()
}
