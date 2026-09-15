package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/tsemitter"
)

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
	funcRangeIndex := ctx.GetFuncRangeIndex()
	h.emitGoInstantiates(state.instantiates, funcRangeIndex, em.FilePath, em)
	h.emitGoTypeRefs(state.typeRefs, funcRangeIndex, em.FilePath, imports, em.PkgName, em)
	h.emitGoValueSels(state.valueSels, goValueSelContext{
		funcRangeIndex: funcRangeIndex, tenv: tenv, paramsByFunc: paramsByFunc,
		imports: imports, filePath: em.FilePath,
	}, em)
	h.emitGoValueIdents(state.valueIdents, funcRangeIndex, em.FilePath, em)
	valueContext := goValueSelContext{funcRangeIndex: funcRangeIndex, tenv: tenv, paramsByFunc: paramsByFunc, imports: imports, filePath: em.FilePath}
	h.emitGoWrites(state.writes, valueContext, em)
	langreferences.CaptureFnValueCandidates(em, src)
	langreferences.CaptureValueRefCandidates(em, src)
}

// ProcessFullValueFlow emits complex intra-file value propagation edges.
func (h *GoHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil {
		return
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	var candidates map[string]bool
	if ctx != nil {
		candidates = ctx.FullValueFlowCandidates
	}
	functionBodies, _ := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, em, goFlowFull, facts, candidates, functionBodies)
}

// ProcessBaseValueFlow emits bounded assignments, direct arguments, and call returns.
func (h *GoHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil {
		return
	}
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	functionBodies, _ := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, em, goFlowBase, facts, nil, functionBodies)
	materializeGoBaseFacts(facts, em)
}
