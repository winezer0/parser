package rust

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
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
	h.emitRustDeferredCalls(em, hc, src)
}

// ProcessSQL emits local sqlx/diesel SQL call-site edges.
func (h *RustHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx == nil || em == nil {
		return
	}
	bodies := h.rustFunctionBodies(em, ctx)
	walkRustNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() != "closure_expression" {
			return true
		}
		startLine := int(node.StartPoint().Row) + 1
		startCol := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
		for _, closure := range em.Result.Nodes {
			if closure == nil || closure.Kind != basetypes.KindClosure || closure.StartLine != startLine || closure.StartCol != startCol || bodies.ByID[closure.ID].Declaration != nil {
				continue
			}
			body := node.ChildByFieldName("body")
			if body == nil {
				body = node
			}
			bodies.ByID[closure.ID] = functions.FunctionBody{Declaration: node, Body: body, StartLine: startLine}
			bodies.Order = append(bodies.Order, closure.ID)
			break
		}
		return false
	})
	langframeworks.EmitSQLCallsiteEdgesAt(src, func(offset int) string { return bodies.FindEnclosingFuncAtByte(uint32(offset)) }, em)
}

// ProcessRoutes emits Rust framework route edges.
func (h *RustHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	h.emitAxumEdges(src, em, ctx)
	h.emitActixEdges(src, em, ctx)
}
