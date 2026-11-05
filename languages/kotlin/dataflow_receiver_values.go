package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refineKotlinCallReceiver preserves actual navigation receiver values at a call occurrence.
func (w *ktFlowWalker) refineKotlinCallReceiver(call *sitter.Node) {
	if w.mode != ktFlowFull || call == nil || call.NamedChildCount() == 0 {
		return
	}
	function := call.NamedChild(0)
	if function.Type() != "navigation_expression" {
		return
	}
	endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, w.exprSources(kotlinNavigationReceiver(function)))
}
