package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/modelutils/importclassification"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/prequery"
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
	importNodeID := em.ToNodeID(basetypes.ToNode{
		FilePath: em.FilePath, Name: rawPath, NodeKind: basetypes.KindImport,
		StartLine: line, PkgName: em.PkgName, IsResolved: true,
	})
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{
		ID: importNodeID, Kind: basetypes.KindImport, Name: rawPath, FilePath: em.FilePath,
		StartLine: line, Language: basetypes.LanguageJavaScript,
		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: importPath}, importSource),
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: importNodeID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	target := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: rawPath, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: target, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindDynamic}, Classification: basetypes.ImportTargetClassification(importSource)}))
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: importPath,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageJavaScript, importPath, "", basetypes.ImportBindingKindDynamic),
		StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindDynamic,
	})
}
