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
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol, Origin: basetypes.OriginASTInferred, Meta: graphcopy.CloneMeta(fact.Meta)}))
		}
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol, Meta: graphcopy.CloneMeta(fact.Meta)}))
	}
	for _, fact := range facts.Calls {
		materializeCSCallFact(fact, em)
	}
}

// materializeCSCallFact preserves one owned invocation contract in both flow modes.
func materializeCSCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter) {
	for _, arg := range fact.ArgumentFacts {
		meta := fact.ArgumentMetadata(arg)
		edge := em.Edge(tsemitter.EdgeSpec{From: arg.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
		em.Result.AddEdge(edge)
	}
	for _, result := range fact.ResultFacts {
		meta := fact.ResultMetadata(result)
		meta[basetypes.MetaReturnsToCall] = true
		meta[basetypes.MetaCallLine] = fact.CallLine
		meta[basetypes.MetaReturnPosition] = result.Position
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Callee, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Origin: basetypes.OriginASTInferred, Meta: meta})
		em.Result.AddEdge(edge)
	}
}
