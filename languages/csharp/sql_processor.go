package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// ProcessSQL emits local EF Core SQL call-site edges.
func (h *CSharpHandler) ProcessSQL(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if ctx == nil || em == nil {
		return
	}
	funcRangeIndex := ctx.GetFuncRangeIndex()
	langutils.EmitSQLCallsiteEdges(src, func(line int) string { return funcRangeIndex.FindEnclosingFunc(line) }, em)
}
