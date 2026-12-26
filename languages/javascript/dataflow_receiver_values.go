package javascript

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/modelutils/callsyntax"
	sitter "github.com/winezer0/parser/tsitter"
)

const jsCallReceiverNamePrefix = "$call_receiver_"

// refineJSCallReceiver keeps actual lexical receiver values at their structural call occurrence.
func (w *jsFlowWalker) refineJSCallReceiver(call *sitter.Node) {
	if w.mode != jsFlowFull || call == nil {
		return
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != operationSyntaxMemberExpression {
		return
	}
	object := function.ChildByFieldName("object")
	values := w.exprSources(object)
	if object != nil && object.Type() == operationSyntaxCallExpression {
		values = w.jsNestedReceiverResult(object)
	}
	target := w.jsCallOccurrenceTarget(call, function)
	site := basetypes.CallFact{Caller: w.ownerID,
		Callee:   w.em.ToNodeID(target),
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
	site.CallSiteID, site.OccurrenceID = w.em.InvocationIdentity(site.Caller, target, call)
	if !endpoints.RefineCallReceiverValues(w.em.Result, site, values) && object != nil && object.Type() == operationSyntaxCallExpression {
		endpoints.MergeCoincidentCallReceivers(w.em.Result, site, values)
	}
}

// jsCallOccurrenceTarget reuses the real structural endpoint before legacy expression fallbacks.
func (w *jsFlowWalker) jsCallOccurrenceTarget(call, function *sitter.Node) basetypes.ToNode {
	fallback := w.resolveJSFlowCallTarget(function)
	if node := w.em.Result.NodeByID(fallback.ID); node != nil && basetypes.IsCallableNodeKind(node.Kind) {
		return fallback
	}
	fact := basetypes.CallFact{Caller: w.ownerID,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		CallCol:  basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}
	if function != nil && function.Type() == operationSyntaxMemberExpression {
		if property := function.ChildByFieldName("property"); property != nil {
			if selected := endpoints.SelectCallOccurrenceMethod(w.em.Result, fact, property.Content(w.src)); selected != "" {
				return basetypes.ToNodeFromID(selected)
			}
		}
	}
	return endpoints.SelectCallOccurrenceTarget(w.em.Result, fact, fallback)
}

// jsNestedReceiverResult materializes the inner call result as the actual receiver value.
func (w *jsFlowWalker) jsNestedReceiverResult(call *sitter.Node) []string {
	function := call.ChildByFieldName("function")
	if function == nil {
		return nil
	}
	line := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	name := jsCallReceiverNamePrefix + strconv.Itoa(int(call.EndByte()))
	value := w.ensureLocalNode(name, line, col)
	callee := w.jsCallOccurrenceTarget(call, function)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(callee), CalleeNode: callee, CallLine: line, CallCol: col}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, call)
	fact.ResultFacts = []basetypes.CallResultFact{{Target: value, Position: 0, Meta: map[string]any{basetypes.MetaCallResultAwaited: callsyntax.CallResultAwaited(call)}}}
	materializeJSCallFact(fact, w.em)
	return []string{value}
}
