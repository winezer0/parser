package python

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	langframeworks "github.com/winezer0/parser/languages/langutils/frameworks"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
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
	h.resolveCallEdges(hc.calls, em, hc.imports, hc.tenv, h.pyFunctionBodies(em, ctx))
}

// ProcessSQL emits SQL call-site edges.
func (h *PyHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	bodies := h.pyCallableBodies(em, ctx)
	langframeworks.EmitSQLCallsiteEdgesAt(src, func(offset int) string { return bodies.FindEnclosingFuncAtByte(uint32(offset)) }, em)
}

func (h *PyHandler) pyCallableBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	bodies := h.pyFunctionBodies(em, ctx)
	walkPyNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() != "lambda" && node.Type() != "generator_expression" {
			return true
		}
		closureID := pyClosureIDAt(node, em.Result)
		if closureID == "" {
			startLine := int(node.StartPoint().Row) + 1
			startCol := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
			closureID = em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
				StartLine: startLine, StartCol: startCol, EndLine: int(node.EndPoint().Row) + 1,
				EndCol:   basetypes.SourceColumnFromTreeSitterColumn(node.EndPoint().Column),
				Language: basetypes.LanguagePython,
			}).ID
		}
		if closureID == "" || bodies.ByID[closureID].Declaration != nil {
			return true
		}
		body := node.ChildByFieldName("body")
		if body == nil {
			body = node
		}
		bodies.ByID[closureID] = functions.FunctionBody{
			Declaration: node, Body: body, StartLine: int(node.StartPoint().Row) + 1,
		}
		bodies.Order = append(bodies.Order, closureID)
		return true
	})
	return bodies
}

// ProcessRoutes emits Python framework route edges.
func (h *PyHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	index := ctx.GetSyntaxFacts(em.Root)
	h.minePyFlaskRoutes(src, em, index)
	h.minePyFastAPIRoutes(src, em, index)
	emitPyLifecycleFacts(index, src, em)
	pyRemoveRouteRegistrationCalls(em.Result, index)
	h.minePyDjangoRoutes(src, em, index)
}
