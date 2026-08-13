package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessAPIFlow emits API-adjacent observations without running value propagation.
func (h *GoHandler) ProcessAPIFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoStringEvents(state.stringEvents, func(line int) string {
		return langutils.FindEnclosingFunc(funcRanges, line)
	}, em)
}

// ProcessStructuralFacts emits Go reads, writes, instantiations, type references, and value references.
func (h *GoHandler) ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, stateOK := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	tenvPtr, tenvOK := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	paramsByFuncPtr, paramsOK := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	if !stateOK || state == nil || !tenvOK || tenvPtr == nil || !importsOK || importsPtr == nil || !paramsOK || paramsByFuncPtr == nil {
		return
	}
	tenv, paramsByFunc, imports := *tenvPtr, *paramsByFuncPtr, *importsPtr
	funcRanges := langutils.BuildFuncRanges(em.Result)
	h.emitGoInstantiates(state.instantiates, funcRanges, em.FilePath, em)
	h.emitGoTypeRefs(state.typeRefs, funcRanges, em.FilePath, em)
	h.emitGoValueSels(state.valueSels, goValueSelContext{
		funcRanges: funcRanges, tenv: tenv, paramsByFunc: paramsByFunc,
		imports: imports, filePath: em.FilePath,
	}, em)
	h.emitGoValueIdents(state.valueIdents, funcRanges, em.FilePath, em)
	h.emitGoWrites(state.writes, funcRanges, tenv, paramsByFunc, em.FilePath, em)
	langutils.CaptureFnValueCandidates(em.Result, em.Root, em.FilePath, src, em.Context)
	langutils.CaptureValueRefCandidates(em.Result, em.Root, em.FilePath, src, em.Context)
}

// ProcessFullValueFlow emits complex intra-file value propagation edges.
func (h *GoHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil {
		return
	}
	var facts *basetypes.FlowFactCache
	if ctx != nil {
		facts = ctx.Facts
	}
	var candidates map[string]bool
	if ctx != nil {
		candidates = ctx.FullValueFlowCandidates
	}
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, em, goFlowFull, facts, candidates)
}

// ProcessBaseValueFlow emits bounded assignments, direct arguments, and call returns.
func (h *GoHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil {
		return
	}
	if ctx != nil && ctx.Facts != nil {
		ctx.Facts.BeginCollection()
	}
	var facts *basetypes.FlowFactCache
	if ctx != nil {
		facts = ctx.Facts
	}
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, em, goFlowBase, facts, nil)
	materializeGoBaseFacts(facts, em)
}

// ProcessReturnsTo emits call return binding edges without full value propagation.
func (h *GoHandler) ProcessReturnsTo(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil {
		return
	}
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, em, goFlowReturnsTo, nil, nil)
}
