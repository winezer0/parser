package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// ProcessSQL emits SQL callsite edges.
// It implements the SQLProcessor interface and is scheduled by the pipeline after ExtractNodes completes.
func (h *PyHandler) ProcessSQL(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	callerFor := func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }
	langutils.EmitSQLCallsiteEdges(src, callerFor, em)
}
