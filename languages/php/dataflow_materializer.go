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
		em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), basetypes.EdgeValueFlow, em.FilePath, fact.Line)))
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), fact.Kind, em.FilePath, fact.Line)))
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			edge := basetypes.MakeEdge(argument.Source, fact.CalleeNode, basetypes.EdgeArgOf, em.FilePath, fact.CallLine)
			edge.Meta = clonePhpFactMeta(argument.Meta)
			edge.Meta[basetypes.MetaArgIndex] = argument.Position
			edge.Meta[basetypes.MetaArgPosition] = argument.Position
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			edge := basetypes.MakeEdge(result.Source, basetypes.ToNodeFromID(result.Target), basetypes.EdgeReturnsTo, em.FilePath, fact.CallLine)
			edge.Meta = clonePhpFactMeta(result.Meta)
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}

// clonePhpFactMeta copies optional fact metadata.
func clonePhpFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
