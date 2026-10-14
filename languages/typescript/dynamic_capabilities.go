package typescript

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the TypeScript handler can emit.
func (h *TSHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityReceiverEvidence, basetypes.CapabilityBaseValueFlow}
}

// NewTypeScriptExtractor creates a new TypeScript extractor.
func NewTypeScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewTSHandler())
}

// NewTypeScriptExtractorWithOptions creates a TypeScript extractor with stage options.
func NewTypeScriptExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewTSHandler(), options)
}

// ProcessSQL emits SQL call-site edges.
func (h *TSHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	bodies := h.tsFunctionBodies(em, ctx)
	langframeworks.EmitSQLCallsiteEdgesAt(src, func(offset int) string { return bodies.FindEnclosingFuncAtByte(uint32(offset)) }, em)
}
