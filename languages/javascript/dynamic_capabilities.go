package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript/routing"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

// Capabilities declares semantic evidence that the JavaScript handler can emit.
func (h *JSHandler) Capabilities() basetypes.LanguageCapabilities {
	return basetypes.LanguageCapabilities{basetypes.CapabilityDynamicDispatch, basetypes.CapabilityBaseValueFlow, basetypes.CapabilityCallSiteIdentity, basetypes.CapabilityFullValueFlow}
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
	bodies := h.jsFunctionBodies(em, ctx)
	langframeworks.EmitSQLCallsiteEdgesAt(src, func(offset int) string { return bodies.FindEnclosingFuncAtByte(uint32(offset)) }, em)
}

// ProcessRoutes emits JavaScript framework routing edges.
func (h *JSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	routing.EmitAll(src, em, index)
	jsRemoveRouteRegistrationCalls(em.Result)
}

func (h *JSHandler) emitDynamicImport(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	pathCap := m.Captures["dynamic_import.path"]
	if pathCap == nil {
		return
	}
	rawPath := strings.TrimSpace(pathCap.Text)
	importPath := ""
	if pathCap.Node != nil && (pathCap.Node.Type() == "string" || pathCap.Node.Type() == "template_string") {
		importPath = strings.Trim(rawPath, "\"'`")
	}
	line := basetypes.SourceLineFromZeroBased(pathCap.StartLine)
	importSource := jsImportSource(importPath)
	if importPath != "" {
		importPath, importSource = em.ApplyImportContext(importPath, importSource)
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: importPath,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageJavaScript, importPath, "", basetypes.ImportBindingKindDynamic),
		StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindDynamic,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
	})
}
