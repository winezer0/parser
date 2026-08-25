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
			em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), basetypes.EdgeValueFlow, em.FilePath, fact.Line)))
		}
	}
	for _, fact := range facts.Returns {
		em.Result.AddEdge(em.PrepareEdge(basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), fact.Kind, em.FilePath, fact.Line)))
	}
	for _, fact := range facts.Calls {
		for _, arg := range fact.ArgumentFacts {
			edge := basetypes.MakeEdge(arg.Source, fact.CalleeNode, basetypes.EdgeArgOf, em.FilePath, fact.CallLine)
			edge.Meta = map[string]any{basetypes.MetaArgIndex: arg.Position, basetypes.MetaArgPosition: arg.Position}
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
		for _, result := range fact.ResultFacts {
			edge := basetypes.MakeEdge(result.Source, basetypes.ToNodeFromID(result.Target), basetypes.EdgeReturnsTo, em.FilePath, fact.CallLine)
			edge.Meta = result.Meta
			em.Result.AddEdge(em.PrepareEdge(edge))
		}
	}
}
