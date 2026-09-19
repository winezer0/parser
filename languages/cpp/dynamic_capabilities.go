package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the C++ handler can emit.
func (h *CppHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityTypeInference,
		basetypes.CapabilityTypeRelations,
		basetypes.CapabilityBaseValueFlow,
	}
}

// NewCppExtractor creates a new C++ extractor.
func NewCppExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCppHandler())
}

// NewCppExtractorWithOptions creates a C++ extractor with stage options.
func NewCppExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewCppHandler(), options)
}

// ProcessCalls emits deferred C++ call edges.
func (h *CppHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[cppHandlerContext](ctx, cppCtxKey)
	if !ok {
		return
	}
	h.emitCppDeferredCalls(em, src, hc.calls, hc.nsMap, hc.funcRanges, hc.localTypeEnvs)
}
