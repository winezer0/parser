package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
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
	functionBodies, _ := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	h.emitGoInstantiates(state.instantiates, functionBodies, em.FilePath, em)
	h.emitGoTypeRefs(state.typeRefs, functionBodies, em.FilePath, imports, em.PkgName, em)
	h.emitGoValueSels(state.valueSels, goValueSelContext{
		funcRangeIndex: funcRangeIndex, functionBodies: functionBodies, tenv: tenv, paramsByFunc: paramsByFunc,
		imports: imports, filePath: em.FilePath, source: src, localTypes: state.localTypes,
	}, em)
	h.emitGoValueIdents(state.valueIdents, funcRangeIndex, functionBodies, em.FilePath, em)
	valueContext := goValueSelContext{funcRangeIndex: funcRangeIndex, functionBodies: functionBodies, tenv: tenv, paramsByFunc: paramsByFunc, imports: imports, filePath: em.FilePath, source: src, localTypes: state.localTypes}
	h.emitGoWrites(state.writes, valueContext, em)
	callableBodies := goCallableBodies(em, ctx)
	ownerAt := func(node *sitter.Node) string { return goCallableOwner(node, callableBodies) }
	langreferences.CaptureFnValueCandidates(em, src, ownerAt)
	langreferences.CaptureValueRefCandidates(em, src, ownerAt)
}

// ProcessFullValueFlow emits complex intra-file value propagation edges.
func (h *GoHandler) ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	tenvPtr, tenvOK := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, paramsByFuncOK := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil || !tenvOK || tenvPtr == nil || !paramsByFuncOK || paramsByFuncPtr == nil {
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
	functionBodies := goCallableBodies(em, ctx)
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, *tenvPtr, *paramsByFuncPtr, em, goFlowFull, facts, candidates, functionBodies)
	h.emitGoPackageInitializerDataflows(src, em, *importsPtr, *tenvPtr, *paramsByFuncPtr, functionBodies, goFlowFull, facts, candidates)
}

// ProcessBaseValueFlow emits bounded assignments, direct arguments, and call returns.
func (h *GoHandler) ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	paramNamesByFuncPtr, paramsOK := basetypes.GetTyped[map[string]map[string]bool](ctx, goParamNamesKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	tenvPtr, tenvOK := basetypes.GetTyped[typeEnv](ctx, goTenvKey)
	paramsByFuncPtr, paramsByFuncOK := basetypes.GetTyped[map[string]typeEnv](ctx, goParamsKey)
	if !paramsOK || paramNamesByFuncPtr == nil || !importsOK || importsPtr == nil || !tenvOK || tenvPtr == nil || !paramsByFuncOK || paramsByFuncPtr == nil {
		return
	}
	if ctx != nil && ctx.GetFlowFactBuilder() != nil {
		ctx.GetFlowFactBuilder().BeginCollection()
	}
	var facts *basetypes.FlowFactBuilder
	if ctx != nil {
		facts = ctx.GetFlowFactBuilder()
	}
	functionBodies := goCallableBodies(em, ctx)
	h.emitGoFuncDataflows(em.Result, src, *paramNamesByFuncPtr, *importsPtr, *tenvPtr, *paramsByFuncPtr, em, goFlowBase, facts, nil, functionBodies)
	h.emitGoPackageInitializerDataflows(src, em, *importsPtr, *tenvPtr, *paramsByFuncPtr, functionBodies, goFlowBase, facts, nil)
	materializeGoBaseFacts(facts, em)
}
