package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refineRsCallReceiver preserves the value of a method's actual receiver.
func (w *rsFlowWalker) refineRsCallReceiver(call *sitter.Node) {
	if w.mode != rsFlowFull || call == nil {
		return
	}
	function := rustCallFunction(call)
	if function == nil {
		return
	}
	endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID,
		CallLine: rustPosition(call).Line, CallCol: rustPosition(call).Column}, w.exprSources(function.ChildByFieldName(operationValueField)))
}
