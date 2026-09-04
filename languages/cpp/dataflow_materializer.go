package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// materializeCppBaseFacts emits C++ basic flow edges from collected facts.
func materializeCppBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		if fact.Source != "" && fact.Target != "" {
			em.Result.AddEdge(em.PrepareEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line})))
		}
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.PrepareEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: fact.Kind, Line: fact.Line})))
	}
	for _, fact := range facts.Calls {
		for _, arg := range fact.ArgumentFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: arg.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine})
			edge.Meta = map[string]any{basetypes.MetaArgIndex: arg.Position, basetypes.MetaArgPosition: arg.Position}
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: result.Source, To: basetypes.ToNodeFromID(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine})
			edge.Meta = result.Meta
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}
