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
		materializeKotlinAssignmentFact(fact, em)
	}
	for _, fact := range facts.Returns {
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol})
		em.Result.AddEdge(edge)
	}
	for _, fact := range facts.Calls {
		materializeKotlinCallFact(fact, em)
	}
}

// materializeKotlinAssignmentFact preserves actual assignment ownership and source columns in both modes.
func materializeKotlinAssignmentFact(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow,
		Line: fact.Line, SourceCol: fact.SourceCol, Origin: basetypes.OriginASTInferred, Meta: fact.Meta}))
}

// materializeKotlinCallFact owns argument/result emission for both collected and Full-only calls.
func materializeKotlinCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter) {
	for _, argument := range fact.ArgumentFacts {
		meta := fact.ArgumentMetadata(argument)
		edge := em.Edge(tsemitter.EdgeSpec{From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol, Meta: meta})
		em.Result.AddEdge(edge)
	}
	for _, result := range fact.ResultFacts {
		source := result.Source
		if source == "" {
			source = fact.Callee
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: source, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Origin: basetypes.OriginASTInferred, Meta: fact.ResultMetadata(result)})
		em.Result.AddEdge(edge)
	}
}
