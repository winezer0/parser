package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refineJavaCallReceiver preserves lexical receivers on exact method call occurrences.
func (w *javaFlowWalker) refineJavaCallReceiver(call *sitter.Node) {
	if w.mode != javaFlowFull || call == nil {
		return
	}
	endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, w.javaExprSources(call.ChildByFieldName(sourceAccessObject)))
}
