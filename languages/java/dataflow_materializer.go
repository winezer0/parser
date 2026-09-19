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
		emitJavaFactValueFlow(fact.Source, fact.Target, fact.Line, fact.Meta, em)
	}
	for _, fact := range facts.Returns {
		edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: fact.Kind, Line: fact.Line, Meta: cloneJavaFactMeta(fact.Meta)})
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
		meta := cloneJavaFactMeta(argument.Meta)
		meta[basetypes.MetaArgIndex] = argument.Position
		meta[basetypes.MetaCallerCallable] = fact.Caller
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
		meta := cloneJavaFactMeta(result.Meta)
		meta[basetypes.MetaReturnsToCall] = true
		meta[basetypes.MetaCallLine] = fact.CallLine
		meta[basetypes.MetaReturnPosition] = result.Position
		meta[basetypes.MetaCalleeTarget] = fact.Callee
		meta[basetypes.MetaCallerCallable] = fact.Caller
		applyJavaSemanticMeta(meta, fact.Semantic)
		edge := em.Edge(tsemitter.EdgeSpec{
			From: fact.Callee, To: basetypes.ToNodeFromID(result.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol,
			Origin: basetypes.OriginASTInferred, Meta: meta,
		})
		em.Result.AddEdge(edge)
	}
}

// emitJavaFactValueFlow emits one collected Java assignment edge.
func emitJavaFactValueFlow(source, target string, line int, meta map[string]any, em *tsemitter.NodeEmitter) {
	if source == "" || target == "" || source == target {
		return
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: source, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeValueFlow, Line: line, Meta: cloneJavaFactMeta(meta)})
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
