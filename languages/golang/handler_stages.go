package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessClosures emits captures for declarations created in P0 and ORM table-name overrides.
func (h *GoHandler) ProcessClosures(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	importsPtr, ok := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !ok || importsPtr == nil {
		return
	}
	if facts, found := basetypes.GetTyped[[]goClosureFact](ctx, goClosureFactsKey); found && facts != nil {
		for _, fact := range *facts {
			h.emitGoClosureCaptures(fact.callable.ID, fact.declaration, src, em, *importsPtr)
		}
	}
	h.rewireORMTableNameOverrides(em.Root, src, em)
}

// goCallableBodies indexes top-level and nested callable bodies for later stages.
func goCallableBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	base, ok := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	if !ok || base == nil {
		base = functions.BuildFunctionBodyIndex(em.Root, ctx.GetFuncRangeIndex(), "function_declaration", "method_declaration")
	}
	return base
}

// ProcessSQL detects SQL queries and SQL call sites.
func (h *GoHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, stateOK := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !stateOK || state == nil || !importsOK || importsPtr == nil {
		return
	}
	imports := *importsPtr
	functionBodies := goCallableBodies(em, ctx)
	dialect := inferGoSQLDialect(imports)
	h.emitGoSQLEvents(state.sqlEvents, dialect,
		func(offset uint32) string { return goCallableOwnerAtByte(offset, functionBodies) }, em)
	h.emitGoSQLCallsiteEdges(src,
		func(offset int) string { return goCallableOwnerAtByte(uint32(offset), functionBodies) }, em)
}

// ProcessRoutes detects Gin and router registrations.
func (h *GoHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	bodies, ok := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	if !ok || bodies == nil {
		bodies = functions.BuildFunctionBodyIndex(em.Root, ctx.GetFuncRangeIndex(), "function_declaration", "method_declaration")
	}
	h.emitGoGinRoutes(state.ginEvents,
		func(offset uint32) string { return goCallableOwnerAtByte(offset, bodies) }, em)
	h.emitGoRouterFacts(state.routerFacts,
		func(offset uint32) string { return goCallableOwnerAtByte(offset, bodies) }, em)
	if bodies, ok := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey); ok {
		h.emitGoRouterFacts(goRouterExportFacts(src, em.Result, bodies),
			func(offset uint32) string { return goCallableOwnerAtByte(offset, bodies) }, em)
	}
	if imports, ok := basetypes.GetTyped[map[string]string](ctx, goImportsKey); ok && imports != nil {
		h.emitGoGorillaRoutes(src, *imports, bodies, em)
	}
}
