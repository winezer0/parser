package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the JavaScript handler can emit.
func (h *JSHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch}
}

// NewJavaScriptExtractor creates a new JavaScript extractor.
func NewJavaScriptExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewJSHandler())
}

// NewJavaScriptExtractorWithOptions creates a JavaScript extractor with stage options.
func NewJavaScriptExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewJSHandler(), options)
}

// ProcessSQL emits SQL call-site edges.
func (h *JSHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	callerFor := func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }
	langutils.EmitSQLCallsiteEdges(src, callerFor, em)
}

// ProcessRoutes emits JavaScript framework routing edges.
func (h *JSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.mineJSExpressRoutes(src, em, index)
	h.emitJSFastifyRoutes(index, src, em)
	h.mineJSHonoRoutes(src, em, index)
	h.mineJSNextJSRoutes(src, em, index)
}
