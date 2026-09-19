package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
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
	funcRangeIndex := ctx.GetFuncRangeIndex()
	callerFor := func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }
	langframeworks.EmitSQLCallsiteEdges(src, callerFor, em)
}

// ProcessRoutes emits JavaScript framework routing edges.
func (h *JSHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.mineJSExpressRoutes(src, em, index)
	h.emitJSFastifyRoutes(index, src, em)
	h.mineJSHonoRoutes(src, em, index)
	h.mineJSNextJSRoutes(src, em, index)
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
	line := pathCap.StartLine + 1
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
