package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/returns"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the C handler can emit.
func (h *CHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityBaseValueFlow,
	}
}

// NewCExtractor creates a new C extractor.
func NewCExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCHandler())
}

// NewCExtractorWithOptions creates a C extractor with stage options.
func NewCExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewCHandler(), options)
}

// ProcessCalls emits call edges for delayed collection.
func (h *CHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cHandlerContext](ctx, cHandlerCtxKey)
	if !ok {
		return
	}
	for _, cl := range hc.calls {
		callerID := cOwnerAtNode(hc.functionBodies, cl.node)
		if callerID == "" {
			continue
		}
		toNode, meta := cCallBinding(em.Result, cl.node, cl.name)
		if meta[basetypes.MetaLexicalState] == basetypes.LexicalAbsent && emitCDynamicCall(em, cl, callerID, src) {
			continue
		}
		meta = returns.MergeReturnUsageMeta(meta, cl.node, src, returns.ExplicitReturnUsageSpec)
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: cl.line, SourceNode: cl.node, ArgCount: cl.argCount, Meta: meta}))
	}
}
