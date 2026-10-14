package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func goCallableBodies(em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) *functions.FunctionBodyIndex {
	base, ok := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey)
	if !ok || base == nil {
		base = functions.BuildFunctionBodyIndex(em.Root, ctx.GetFuncRangeIndex(), "function_declaration", "method_declaration")
	}
	bodies := &functions.FunctionBodyIndex{ByID: make(map[string]functions.FunctionBody, len(base.ByID)), Order: append([]string(nil), base.Order...)}
	for id, entry := range base.ByID {
		bodies.ByID[id] = entry
	}
	walkGoNodes(em.Root, func(node *sitter.Node) bool {
		if node.Type() != "func_literal" {
			return true
		}
		startLine := int(node.StartPoint().Row) + 1
		startCol := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
		for _, candidate := range em.Result.Nodes {
			if candidate == nil || candidate.Kind != basetypes.KindClosure || candidate.StartLine != startLine || candidate.StartCol != startCol || bodies.ByID[candidate.ID].Declaration != nil {
				continue
			}
			body := node.ChildByFieldName("body")
			if body == nil {
				body = node
			}
			bodies.ByID[candidate.ID] = functions.FunctionBody{Declaration: node, Body: body, StartLine: startLine}
			bodies.Order = append(bodies.Order, candidate.ID)
			break
		}
		return true
	})
	return bodies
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
		func(offset uint32) string { return functionBodies.FindEnclosingFuncAtByte(offset) }, em)
	h.emitGoSQLCallsiteEdges(src,
		func(offset int) string { return functionBodies.FindEnclosingFuncAtByte(uint32(offset)) }, em)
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
		func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
	h.emitGoRouterFacts(state.routerFacts,
		func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
	if bodies, ok := basetypes.GetTyped[functions.FunctionBodyIndex](ctx, goBodiesKey); ok {
		h.emitGoRouterFacts(goRouterExportFacts(src, em.Result, bodies),
			func(offset uint32) string { return bodies.FindEnclosingFuncAtByte(offset) }, em)
	}
	if imports, ok := basetypes.GetTyped[map[string]string](ctx, goImportsKey); ok && imports != nil {
		h.emitGoGorillaRoutes(src, *imports, bodies, em)
	}
}
