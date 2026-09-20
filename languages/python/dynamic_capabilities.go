package python

import (
	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the Python handler can emit.
func (h *PyHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{
		basetypes.CapabilityDynamicDispatch,
		basetypes.CapabilityReceiverEvidence,
		basetypes.CapabilityBaseValueFlow, basetypes.CapabilityCallSiteIdentity, basetypes.CapabilityFullValueFlow,
	}
}

// NewPythonExtractor creates a new Python extractor.
func NewPythonExtractor() *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipeline(NewPyHandler())
}

// NewPythonExtractorWithOptions creates a Python extractor with stage options.
func NewPythonExtractorWithOptions(options pipeline.ExtractOptions) *pipeline.ExtractPipeline {
	return pipeline.NewExtractPipelineWithOptions(NewPyHandler(), options)
}

// ProcessCalls emits call edges as the CallProcessor implementation.
func (h *PyHandler) ProcessCalls(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	hc, ok := basetypes.GetTyped[pyHandlerContext](ctx, pyCtxKey)
	if !ok {
		return
	}
	h.resolveCallEdges(hc.calls, em, hc.imports, hc.tenv)
}

// ProcessSQL emits SQL call-site edges.
func (h *PyHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	callerFor := func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }
	langframeworks.EmitSQLCallsiteEdges(src, callerFor, em)
}

// ProcessRoutes emits Python framework route edges.
func (h *PyHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.minePyFlaskRoutes(src, em, index)
	h.minePyFastAPIRoutes(src, em, index)
	h.minePyDjangoRoutes(src, em, index)
}
