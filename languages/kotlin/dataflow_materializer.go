package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// materializeKotlinBaseFacts emits Kotlin basic flow edges from collected facts.
func materializeKotlinBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		if fact.Source == "" || fact.Target == "" || fact.Source == fact.Target {
			continue
		}
		em.Result.AddEdge(em.PrepareEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line})))
	}
	for _, fact := range facts.Returns {
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: fact.Kind, Line: fact.Line})
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			edge := em.Edge(tsemitter.EdgeSpec{From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine})
			edge.Meta = cloneKotlinFactMeta(argument.Meta)
			edge.Meta[basetypes.MetaArgIndex] = argument.Position
			edge.Meta[basetypes.MetaArgPosition] = argument.Position
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			source := result.Source
			if source == "" {
				source = fact.Callee
			}
			edge := em.Edge(tsemitter.EdgeSpec{From: source, To: basetypes.ToNodeFromID(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine})
			edge.Meta = cloneKotlinFactMeta(result.Meta)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

// cloneKotlinFactMeta copies optional fact metadata.
func cloneKotlinFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
