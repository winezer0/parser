package endpoints

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// EmitConstructionCall records an actual constructor invocation selected by a language adapter.
func EmitConstructionCall(em *tsemitter.NodeEmitter, fact basetypes.CallFact) {
	if em == nil || fact.Caller == "" || fact.Callee == "" || fact.CallLine <= 0 || fact.CallCol <= 0 {
		return
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Caller, To: fact.CalleeNode,
		Kind: basetypes.EdgeCalls, Line: fact.CallLine, SourceCol: fact.CallCol,
		Meta: map[string]any{basetypes.MetaCallerCallable: fact.Caller, basetypes.MetaCalleeTarget: fact.Callee,
			basetypes.MetaCallSiteID: fact.CallSiteID, basetypes.MetaOccurrenceID: fact.OccurrenceID, basetypes.MetaIsConstructor: true}}))
}
