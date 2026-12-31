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
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol}))
		}
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol}))
	}
	for _, fact := range facts.Calls {
		for _, arg := range fact.ArgumentFacts {
			edge := em.Edge(tsemitter.EdgeSpec{
				From: arg.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol,
				Meta: fact.ArgumentMetadata(arg),
			})
			em.Result.AddEdge(edge)
		}
		for _, result := range fact.ResultFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: result.Source, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Origin: basetypes.OriginASTInferred, Meta: fact.ResultMetadata(result)})
			em.Result.AddEdge(edge)
		}
	}
}
