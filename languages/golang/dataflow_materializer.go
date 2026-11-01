package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// materializeGoBaseFacts emits all basic flow edges collected by BaseValueFlow.
func materializeGoBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		emitGoMaterializedValueFlow(fact.Source, fact.Target, fact.Line, fact.Meta, em)
	}
	for _, fact := range facts.Returns {
		if fact.Source == "" || fact.Target == "" {
			continue
		}
		meta := cloneGoFactMeta(fact.Meta)
		meta[basetypes.MetaReturnPosition] = fact.Position
		if fact.Kind == basetypes.EdgeReturnsTo {
			edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: basetypes.ToNodeFromID(fact.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.Line, Meta: meta})
			em.Result.AddEdge(edge)
			continue
		}
		emitGoMaterializedValueFlow(fact.Source, fact.Target, fact.Line, meta, em)
	}
	for _, fact := range facts.Calls {
		materializeGoCallFact(fact, em)
	}
}

// materializeGoCallFact emits call argument and result edges from one call fact.
func materializeGoCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter) {
	for _, argument := range fact.ArgumentFacts {
		if argument.Source == "" {
			continue
		}
		meta := cloneGoFactMeta(argument.Meta)
		meta[basetypes.MetaArgIndex] = argument.Position
		meta[basetypes.MetaCalleeTarget] = fact.Callee
		meta[basetypes.MetaCallerCallable] = fact.Caller
		edge := em.Edge(tsemitter.EdgeSpec{
			From: argument.Source, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf, Line: fact.CallLine, SourceCol: fact.CallCol,

			Origin: basetypes.OriginASTInferred, Meta: meta, Classification: basetypes.TargetClassification{ModuleClass: fact.CallClassification.ModuleClass, State: fact.CallClassification.State, Relation: fact.CallClassification.Relation, Evidence: fact.CallClassification.Evidence, Boundary: fact.CallClassification.Boundary},
		})
		em.Result.AddEdge(edge)
	}
	for _, result := range fact.ResultFacts {
		if result.Target == "" {
			continue
		}
		emitGoReturnsTo(fact, result, em)
	}
}

// emitGoReturnsTo emits a call result binding from a materialized fact.
func emitGoReturnsTo(fact basetypes.CallFact, result basetypes.CallResultFact, em *tsemitter.NodeEmitter) {
	toNode := basetypes.ToNodeFromID(result.Target)
	meta := cloneGoFactMeta(result.Meta)
	meta[basetypes.MetaReturnsToCall] = true
	meta[basetypes.MetaCallLine] = fact.CallLine
	meta[basetypes.MetaReturnPosition] = result.Position
	meta[basetypes.MetaCalleeTarget] = fact.Callee
	meta[basetypes.MetaCallerCallable] = fact.Caller
	applyGoSemanticMeta(meta, fact.Semantic)
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Callee, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Origin: basetypes.OriginASTInferred, Meta: meta})
	em.Result.AddEdge(edge)
}

// emitGoMaterializedValueFlow emits a basic value flow edge from a collected fact.
func emitGoMaterializedValueFlow(source, target string, line int, meta map[string]any, em *tsemitter.NodeEmitter) {
	if source == "" || target == "" || source == target {
		return
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: source, To: basetypes.ToNodeFromID(target), Kind: basetypes.EdgeValueFlow, Line: line, Meta: cloneGoFactMeta(meta)})
	em.Result.AddEdge(edge)
}

// applyGoSemanticMeta copies semantic call metadata to an edge.
func applyGoSemanticMeta(meta map[string]any, fact basetypes.FlowSemanticFact) {
	if meta == nil || fact.Category == "" {
		return
	}
	meta[basetypes.MetaSemanticCategory] = fact.Category
	meta[basetypes.MetaHelper] = fact.Helper
	if fact.QueryKey != "" {
		meta[basetypes.MetaQueryKey] = fact.QueryKey
	}
}

// cloneGoFactMeta copies optional metadata before attaching it to an edge.
func cloneGoFactMeta(meta map[string]any) map[string]any {
	if len(meta) == 0 {
		return map[string]any{}
	}
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}
