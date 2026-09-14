package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessSQL detects SQL queries and SQL call sites.
func (h *GoHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, stateOK := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	importsPtr, importsOK := basetypes.GetTyped[map[string]string](ctx, goImportsKey)
	if !stateOK || state == nil || !importsOK || importsPtr == nil {
		return
	}
	imports := *importsPtr
	funcRangeIndex := ctx.GetFuncRangeIndex()
	dialect := inferGoSQLDialect(imports)
	h.emitGoSQLEvents(state.sqlEvents, dialect,
		func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
	h.emitGoSQLCallsiteEdges(src,
		func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
}

// ProcessRoutes detects Gin and router registrations.
func (h *GoHandler) ProcessRoutes(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	state, ok := basetypes.GetTyped[goQueryState](ctx, goStateKey)
	if !ok || state == nil {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	h.emitGoGinRoutes(state.ginEvents,
		func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
	h.emitGoRouterFacts(state.routerFacts,
		func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
	if bodies, ok := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey); ok {
		h.emitGoRouterFacts(goRouterExportFacts(src, em.Result, bodies),
			func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
	}
	if imports, ok := basetypes.GetTyped[map[string]string](ctx, goImportsKey); ok && imports != nil {
		h.emitGoGorillaRoutes(src, *imports, funcRangeIndex, em)
	}
}
