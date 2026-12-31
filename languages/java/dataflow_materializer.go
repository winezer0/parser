package java

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// materializeJavaBaseFacts emits Java basic flow edges from collected facts.
func materializeJavaBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		emitJavaFactValueFlow(fact, em)
	}
	for _, fact := range facts.Returns {
		meta := cloneJavaFactMeta(fact.Meta)
		meta[basetypes.MetaReturnPosition] = fact.Position
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: fact.Kind, Line: fact.Line, SourceCol: fact.SourceCol, Meta: meta})
		em.Result.AddEdge(edge)
	}
	for _, fact := range facts.Calls {
		materializeJavaCallFact(fact, em)
	}
}

// materializeJavaCallFact emits argument and call-result edges for one call.
func materializeJavaCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter) {
	for _, argument := range fact.ArgumentFacts {
		if argument.Source == "" {
			continue
		}
		meta := fact.ArgumentMetadata(argument)
		applyJavaSemanticMeta(meta, fact.Semantic)
		edge := em.Edge(tsemitter.EdgeSpec{
			From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol,
			Origin: basetypes.OriginASTInferred, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
		})
		em.Result.AddEdge(edge)
	}
	for _, result := range fact.ResultFacts {
		if result.Target == "" {
			continue
		}
		meta := fact.ResultMetadata(result)
		meta[basetypes.MetaReturnsToCall] = true
		meta[basetypes.MetaCallLine] = fact.CallLine
		meta[basetypes.MetaReturnPosition] = result.Position
		applyJavaSemanticMeta(meta, fact.Semantic)
		edge := em.Edge(tsemitter.EdgeSpec{
			From: fact.Callee, To: em.Result.EndpointIdentity(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol,
			Origin: basetypes.OriginASTInferred, Meta: meta,
		})
		em.Result.AddEdge(edge)
	}
}

// emitJavaFactValueFlow emits one collected Java assignment edge.
func emitJavaFactValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	if fact.Source == "" || fact.Target == "" || fact.Source == fact.Target {
		return
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol, Meta: cloneJavaFactMeta(fact.Meta)})
	em.Result.AddEdge(edge)
}

// applyJavaSemanticMeta copies semantic call metadata to an edge.
func applyJavaSemanticMeta(meta map[string]any, fact basetypes.FlowSemanticFact) {
	if meta == nil || fact.Category == "" {
		return
	}
	meta[basetypes.MetaSemanticCategory] = fact.Category
	meta[basetypes.MetaHelper] = fact.Helper
}

// cloneJavaFactMeta copies optional fact metadata before edge emission.
func cloneJavaFactMeta(meta map[string]any) map[string]any {
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
