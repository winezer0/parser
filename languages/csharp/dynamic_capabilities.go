package csharp

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the C# handler can emit.
func (h *CSharpHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityReceiverEvidence, basetypes.CapabilityTypeRelations, basetypes.CapabilityStdlibResolution}
}

// NewCSharpExtractor creates a new C# extractor.
func NewCSharpExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewCSharpHandler())
}

// NewCSharpExtractorWithOptions creates a C# extractor with stage options.
func NewCSharpExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewCSharpHandler(), options)
}

// ProcessSQL emits local EF Core SQL call-site edges.
func (h *CSharpHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx == nil || em == nil {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	langframeworks.EmitSQLCallsiteEdges(src, func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
}
