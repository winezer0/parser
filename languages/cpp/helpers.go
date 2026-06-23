package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// funcRange 函数行范围，使用 langutils.FuncRange 统一实现
type funcRange = langutils.FuncRange

// buildFuncRanges 构建函数行范围列表，委托给 langutils
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

// findEnclosingFunc 查找包含给定行号的函数，委托给 langutils
func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}
