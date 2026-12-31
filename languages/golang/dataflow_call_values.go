package golang

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const goCallResultName = "$call_result"

// callFactFor preserves the exact AST call span in every derived argument and result fact.
func (w *goFlowWalker) callFactFor(call *sitter.Node, target basetypes.ToNode) basetypes.CallFact {
	if call == nil {
		return basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target}
	}
	if !target.IsResolved && target.ArgCount == nil {
		if argc := arity.CountFieldArguments(call, "arguments"); argc != nil {
			target.ID, target.ArgCount = "", argc
		}
	}
	line, column := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target, CallLine: line, CallCol: column}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: target, Kind: basetypes.EdgeCalls, SourceNode: call})
	identity := basetypes.DataflowFactFromEdge(edge)
	fact.CallSiteID, fact.OccurrenceID = identity.CallSiteID, identity.OccurrenceID
	return fact
}

// baseCallReceiverValues records lexical object identity without enabling full mutable-content analysis.
func (w *goFlowWalker) baseCallReceiverValues(call *sitter.Node, target basetypes.ToNode) []string {
	if w.mode != goFlowBase {
		return nil
	}
	receiver := w.opaqueCallReceiver(call)
	if receiver == nil {
		return nil
	}
	values := w.simpleExprSources(receiver)
	if nested := goUnderlyingCallExpression(receiver); nested != nil {
		callee := w.calleeRef(nested)
		if validCalleeTarget(callee) {
			values = []string{w.nestedCallResult(nested, callee)}
		}
	}
	if len(values) > 0 {
		endpoints.RefineCallReceiverValues(w.em.Result, w.callFactFor(call, target), values)
	}
	return values
}

// nestedCallResult materializes the actual first result consumed by an enclosing expression.
// Occurrence position and callable ownership prevent two calls from sharing the callee as a value.
func (w *goFlowWalker) nestedCallResult(call *sitter.Node, target basetypes.ToNode) string {
	line := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	node := w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindLocal, Name: goCallResultName, FilePath: w.filePath,
		StartLine: line, StartCol: column, EndLine: basetypes.SourceLineFromTreeSitterRow(call.EndPoint().Row),
		EndCol:   basetypes.SourceColumnFromTreeSitterColumn(call.EndPoint().Column),
		QualName: w.ownerID + "." + goCallResultName + "." + strconv.FormatUint(uint64(call.EndByte()), 10), Language: basetypes.LanguageGo,
		Meta: map[string]any{basetypes.MetaCallerCallable: w.ownerID},
	})
	w.em.Result.AddNode(node)
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: node.ID, To: w.em.Result.EndpointIdentity(w.ownerID),
		Kind: basetypes.EdgeMemberOf, SourceNode: call, Origin: basetypes.OriginASTResolved}))
	fact := w.callFactFor(call, target)
	result := basetypes.CallResultFact{Target: node.ID, Position: 0}
	_, localFunction := w.topLevelFuncs[target.Name]
	if !target.IsResolved && !localFunction {
		// An unresolved source cannot be persisted as a graph endpoint.
		result.Source = w.ownerID
		result.Meta = map[string]any{basetypes.MetaCandidate: true, basetypes.MetaValueProof: basetypes.ValueProofCandidate,
			basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueCall}
	}
	emitGoReturnsTo(fact, result, w.em)
	return node.ID
}
