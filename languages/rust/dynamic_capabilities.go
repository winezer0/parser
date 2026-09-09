package rust

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the Rust handler can emit.
func (h *RustHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeRelations,
	}
}

// ProcessCalls emits deferred Rust call edges.
func (h *RustHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[rustHandlerContext](ctx, rustCtxKey)
	if !ok {
		return
	}
	h.emitRustDeferredCalls(em, hc.tenv, hc.aliases, hc.calls, src)
}

// ProcessSQL emits local sqlx/diesel SQL call-site edges.
func (h *RustHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx == nil || em == nil {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	langframeworks.EmitSQLCallsiteEdges(src, func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
}

// ProcessRoutes emits Rust framework route edges.
func (h *RustHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAxumEdges(src, em, ctx)
	h.emitActixEdges(src, em, ctx)
}

// rustRouteHandlerName returns the callable name associated with a route attribute.
func rustRouteHandlerName(result *basetypes.ExtractionResult, callerID string) string {
	if result == nil {
		return ""
	}
	for _, node := range result.Nodes {
		if node != nil && node.ID == callerID {
			return node.Name
		}
	}
	return ""
}
