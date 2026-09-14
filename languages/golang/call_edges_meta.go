package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/tsemitter"
)

// ensureGoEdgeSpecMeta returns a writable construction-time metadata map.
func ensureGoEdgeSpecMeta(spec *tsemitter.EdgeSpec) map[string]any {
	if spec.Meta == nil {
		spec.Meta = map[string]any{}
	}
	return spec.Meta
}

// stampGoImportCallCandidate records import binding evidence for a Go selector call.
func stampGoImportCallCandidate(spec *tsemitter.EdgeSpec, call goDeferredCall, imports map[string]string) {
	if spec == nil || !call.isSelector {
		return
	}
	importPath, ok := imports[call.receiver]
	if !ok || importPath == "" || call.method == "" {
		return
	}
	meta := ensureGoEdgeSpecMeta(spec)
	meta[basetypes.MetaImportPath] = importPath
	meta[basetypes.MetaImportLocalName] = call.receiver
	meta[basetypes.MetaBindingOrigin] = basetypes.OriginASTResolved
	meta[basetypes.MetaResolverReason] = basetypes.ResolverReasonCrossFileOrDynamic
}

// stampGoReturnUsage stamps the return value usage classification on the call edge.
func (h *GoHandler) stampGoReturnUsage(spec *tsemitter.EdgeSpec, c goDeferredCall, callerID string, src []byte, paramNamesByFunc map[string]map[string]bool) {
	if spec == nil || c.callNode == nil {
		return
	}
	usage := returns.ClassifyReturnUsage(c.callNode, src, returns.GoReturnUsageSpec)
	ensureGoEdgeSpecMeta(spec)[basetypes.MetaReturnUsage] = usage
	_ = callerID
	_ = paramNamesByFunc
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
