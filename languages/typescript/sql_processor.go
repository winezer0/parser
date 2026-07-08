package typescript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// ProcessSQL 发射 SQL 调用站点边
// 实现 SQLProcessor 接口，在 ExtractNodes 完成后由 Pipeline 调度
func (h *TSHandler) ProcessSQL(root *sitter.Node, src []byte, em *basetypes.NodeEmitter, ctx *basetypes.HandlerCtx) {
	funcRanges := langutils.BuildFuncRanges(em.Result)
	callerFor := func(line int) string { return langutils.FindEnclosingFunc(funcRanges, line) }
	langutils.EmitSQLCallsiteEdges(src, basetypes.LanguageTypeScript, callerFor, em.FilePath, em.Result)
}
