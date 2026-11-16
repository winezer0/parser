package golang

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const goCallResultName = "$call_result"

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
		endpoints.RefineCallReceiverValues(w.em.Result, basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target),
			CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)}, values)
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
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: node.ID, To: basetypes.ToNodeFromID(w.ownerID),
		Kind: basetypes.EdgeMemberOf, SourceNode: call, Origin: basetypes.OriginASTResolved}))
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: w.em.ToNodeID(target), CalleeNode: target, CallLine: line, CallCol: column}
	result := basetypes.CallResultFact{Target: node.ID, Position: 0}
	_, localFunction := w.topLevelFuncs[target.Name]
	if basetypes.IsUnresolvedTarget(fact.Callee) && !localFunction {
		// An unresolved source cannot be persisted as a graph endpoint.
		result.Source = w.ownerID
		result.Meta = map[string]any{basetypes.MetaCandidate: true, basetypes.MetaValueProof: basetypes.ValueProofCandidate,
			basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueCall}
	}
	emitGoReturnsTo(fact, result, w.em)
	return node.ID
}
