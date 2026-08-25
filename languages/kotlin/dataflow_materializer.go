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
		em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), basetypes.EdgeValueFlow, em.FilePath, fact.Line)))
	}
	for _, fact := range facts.Returns {
		edge := basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), fact.Kind, em.FilePath, fact.Line)
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
	for _, fact := range facts.Calls {
		for _, argument := range fact.ArgumentFacts {
			edge := basetypes.MakeEdge(argument.Source, fact.CalleeNode, basetypes.EdgeArgOf, em.FilePath, fact.CallLine)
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
			edge := basetypes.MakeEdge(source, basetypes.ToNodeFromID(result.Target), basetypes.EdgeReturnsTo, em.FilePath, fact.CallLine)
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
