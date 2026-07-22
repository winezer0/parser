package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// ProcessSQL emits SQL call-site edges
// Implements the SQLProcessor interface, dispatched by Pipeline after ExtractNodes completes
func (h *TSHandler) ProcessSQL(src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	callerFor := func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }
	langutils.EmitSQLCallsiteEdges(src, callerFor, em)
}
