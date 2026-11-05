package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refineCSCallReceiver preserves actual receiver values at the structural invocation.
func (w *csFlowWalker) refineCSCallReceiver(call *sitter.Node) {
	if w.mode != csFlowFull || call == nil {
		return
	}
	receiver, _ := csharpCallMemberParts(call.ChildByFieldName("function"))
	endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, w.exprSources(receiver))
}
