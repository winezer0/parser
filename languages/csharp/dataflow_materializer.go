package csharp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/graphcopy"
	"github.com/winezer0/parser/tsemitter"
)

// materializeCSBaseFacts emits C# basic flow edges from collected facts.
func materializeCSBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		if fact.Source != "" && fact.Target != "" {
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, Meta: graphcopy.CloneMeta(fact.Meta)}))
		}
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: fact.Kind, Line: fact.Line, Meta: graphcopy.CloneMeta(fact.Meta)}))
	}
	for _, fact := range facts.Calls {
		for _, arg := range fact.ArgumentFacts {
			meta := graphcopy.CloneMeta(arg.Meta)
			if meta == nil {
				meta = map[string]any{}
			}
			meta[basetypes.MetaArgIndex] = arg.Position
			meta[basetypes.MetaCallerCallable] = fact.Caller
			edge := em.Edge(tsemitter.EdgeSpec{From: arg.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
			em.Result.AddEdge(edge)
		}
		for _, result := range fact.ResultFacts {
			meta := graphcopy.CloneMeta(result.Meta)
			if meta == nil {
				meta = make(map[string]any)
			}
			meta[basetypes.MetaReturnsToCall] = true
			meta[basetypes.MetaCalleeTarget] = fact.Callee
			meta[basetypes.MetaCallerCallable] = fact.Caller
			meta[basetypes.MetaCallLine] = fact.CallLine
			meta[basetypes.MetaReturnPosition] = result.Position
			edge := em.Edge(tsemitter.EdgeSpec{From: fact.Callee, To: basetypes.ToNodeFromID(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
			em.Result.AddEdge(edge)
		}
	}
}
