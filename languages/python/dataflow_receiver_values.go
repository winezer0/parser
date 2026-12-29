package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	sitter "github.com/winezer0/parser/tsitter"
)

// refinePyCallReceiver keeps actual lexical receiver values at their structural call occurrence.
func (w *pyFlowWalker) refinePyCallReceiver(call *sitter.Node) {
	if w.mode != pyFlowFull {
		return
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != operationSyntaxAttribute {
		return
	}
	values := w.exprSources(function.ChildByFieldName(pyObjectField))
	callee := w.pyCallEndpoint(call)
	site := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
	site.CallSiteID, site.OccurrenceID = w.em.InvocationIdentity(site.Caller, site.CalleeNode, call)
	endpoints.RefineCallReceiverValues(w.em.Result, site, values)
}
