package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
)

// funcRange is a function line range, using langutils.FuncRange unified implementation  langutils.FuncRange 
type funcRange = langutils.FuncRange

// buildFuncRanges builds a function line range list, delegates to langutils  langutils
func buildFuncRanges(result *basetypes.ExtractionResult) []funcRange {
	return langutils.BuildFuncRanges(result)
}

// findEnclosingFunc finds the function containing the given line number, delegates to langutils  langutils
func findEnclosingFunc(ranges []funcRange, line int) string {
	return langutils.FindEnclosingFunc(ranges, line)
}
