package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessSQL emits SQL callsite edges.
// It implements the SQLProcessor interface and is scheduled by the pipeline after ExtractNodes completes.
func (h *PyHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRangeIndex := ctx.GetFuncRangeIndex()
	callerFor := func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }
	langutils.EmitSQLCallsiteEdges(src, callerFor, em)
}
