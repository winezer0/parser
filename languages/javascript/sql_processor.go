package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessSQL emits SQL call site edge
// Implement the SQLProcessor interface, which is scheduled by Pipeline after ExtractNodes is completed.
func (h *JSHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	callerFor := func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }
	langutils.EmitSQLCallsiteEdges(src, callerFor, em)
}
