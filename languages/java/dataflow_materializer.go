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
		edge := basetypes.MakeEdge(fact.Source, basetypes.ToNodeFromID(fact.Target), fact.Kind, em.FilePath, fact.Line)
		edge.Meta = cloneJavaFactMeta(fact.Meta)
		em.Result.AddEdge(em.PrepareEdge(edge))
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
		edge := basetypes.MakeEdge(argument.Source, fact.CalleeNode, basetypes.EdgeArgOf, em.FilePath, fact.CallLine)
		edge.ResolutionState = basetypes.ResolutionUnresolved
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = cloneJavaFactMeta(argument.Meta)
		edge.Meta[basetypes.MetaArgPosition] = argument.Position
		applyJavaSemanticMeta(edge.Meta, fact.Semantic)
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
	for _, result := range fact.ResultFacts {
		if result.Target == "" {
			continue
		}
		edge := basetypes.MakeEdge(fact.Callee, basetypes.ToNodeFromID(result.Target), basetypes.EdgeReturnsTo, em.FilePath, fact.CallLine)
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = cloneJavaFactMeta(result.Meta)
		edge.Meta[basetypes.MetaReturnsToCall] = true
		edge.Meta[basetypes.MetaCallLine] = fact.CallLine
		edge.Meta[basetypes.MetaReturnPosition] = result.Position
		edge.Meta[basetypes.MetaCalleeTarget] = fact.Callee
		em.Result.AddEdge(em.PrepareEdge(edge))
	}
}

// emitJavaFactValueFlow emits one collected Java assignment edge.
func emitJavaFactValueFlow(source, target string, line int, meta map[string]any, em *tsemitter.NodeEmitter) {
	if source == "" || target == "" || source == target {
		return
	}
	edge := basetypes.MakeEdge(source, basetypes.ToNodeFromID(target), basetypes.EdgeValueFlow, em.FilePath, line)
	edge.Meta = cloneJavaFactMeta(meta)
	em.Result.AddEdge(em.PrepareEdge(edge))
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
