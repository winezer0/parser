package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// materializePhpBaseFacts emits PHP basic flow edges from collected facts.
func materializePhpBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		if fact.Source == "" || fact.Target == "" || fact.Source == fact.Target {
			continue
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol}))
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol}))
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			meta := fact.ArgumentMetadata(argument)
			edge := em.Edge(tsemitter.EdgeSpec{From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
			em.Result.AddEdge(edge)
		}
		for _, result := range fact.ResultFacts {
			if phpCallHasOutputContentMode(fact, em) {
				continue
			}
			edge := em.Edge(tsemitter.EdgeSpec{From: result.Source, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: fact.ResultMetadata(result)})
			em.Result.AddEdge(edge)
		}
	}
}

// phpCallHasOutputContentMode lets exact call facts override broad base-stage result candidates.
func phpCallHasOutputContentMode(fact basetypes.CallFact, em *tsemitter.NodeEmitter) bool {
	for _, edge := range em.Result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != fact.Caller || edge.SourceFile != em.FilePath || edge.Line != fact.CallLine || edge.SourceCol != fact.CallCol {
			continue
		}
		if edge.Meta[basetypes.MetaCallContentMode] == basetypes.CallContentModeOutput {
			return true
		}
	}
	return false
}
