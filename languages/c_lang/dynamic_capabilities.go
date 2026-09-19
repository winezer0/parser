package c_lang

import (
	"github.com/winezer0/parser/basetypes"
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
		callerID := findEnclosingFunc(hc.funcRanges, cl.line)
		if callerID == "" {
			continue
		}
		if emitCDynamicCall(em, cl, callerID, src) {
			continue
		}
		toNode := basetypes.ToNode{Name: cl.name, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: cl.argCount}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: cl.line, SourceNode: cl.node}))
	}
}
