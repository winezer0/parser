package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/endpoints"
	"github.com/winezer0/parser/tsemitter"
)

// materializeGoBaseFacts emits all basic flow edges collected by BaseValueFlow.
func materializeGoBaseFacts(facts *basetypes.FlowFactBuilder, em *tsemitter.NodeEmitter) {
	if facts == nil || em == nil {
		return
	}
	for _, fact := range facts.Assignments {
		emitGoMaterializedValueFlow(fact, em)
	}
	for _, fact := range facts.Returns {
		if fact.Source == "" || fact.Target == "" {
			continue
		}
		meta := cloneGoFactMeta(fact.Meta)
		meta[basetypes.MetaReturnPosition] = fact.Position
		if fact.Kind == basetypes.EdgeReturnsTo {
			edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeReturnsTo, Line: fact.Line, SourceCol: fact.SourceCol, Meta: meta})
			em.Result.AddEdge(edge)
			continue
		}
		emitGoMaterializedValueFlow(basetypes.AssignmentFact{Source: fact.Source, Target: fact.Target, Line: fact.Line, SourceCol: fact.SourceCol, Meta: meta}, em)
	}
	calls := indexGoMaterializedCalls(em.Result.Edges)
	for _, fact := range facts.Calls {
		materializeGoCallFact(fact, em, calls)
	}
	em.Result.ReplaceEdges(em.Result.Edges)
}

// materializeGoCallFact emits call argument and result edges from one call fact.
func materializeGoCallFact(fact basetypes.CallFact, em *tsemitter.NodeEmitter, calls map[goMaterializedCallSite][]*basetypes.Edge) {
	if fact.CalleeNode.NodeKind == basetypes.KindClosure {
		materializeGoClosureCall(fact, em, calls)
	}
	for _, argument := range fact.ArgumentFacts {
		if argument.Source == "" {
			continue
		}
		meta := fact.ArgumentMetadata(argument)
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

type goMaterializedCallSite struct {
	caller       string
	line, column int
}

// indexGoMaterializedCalls indexes structural calls once before materializing flow facts.
func indexGoMaterializedCalls(edges []*basetypes.Edge) map[goMaterializedCallSite][]*basetypes.Edge {
	calls := make(map[goMaterializedCallSite][]*basetypes.Edge)
	for _, edge := range edges {
		if edge.Kind == basetypes.EdgeCalls && edge.SourceCol > 0 {
			key := goMaterializedCallSite{edge.From, edge.Line, edge.SourceCol}
			calls[key] = append(calls[key], edge)
		}
	}
	return calls
}

// materializeGoClosureCall refines one structural call instead of adding a contradictory second edge.
func materializeGoClosureCall(fact basetypes.CallFact, em *tsemitter.NodeEmitter, calls map[goMaterializedCallSite][]*basetypes.Edge) {
	key := goMaterializedCallSite{fact.Caller, fact.CallLine, fact.CallCol}
	structural := calls[key]
	if fact.CallSiteID != "" && fact.OccurrenceID != "" {
		structural = filterGoCallOccurrence(structural, fact.CallSiteID, fact.OccurrenceID)
	}
	if fact.CallCol > 0 && len(structural) == 1 && (basetypes.IsUnresolvedTarget(structural[0].To) || structural[0].To == fact.Callee) {
		if endpoints.RefineCallableCall(structural[0], fact) {
			return
		}
	}
	meta := map[string]any{basetypes.MetaCallerCallable: fact.Caller, basetypes.MetaCalleeTarget: fact.Callee}
	if fact.CallSiteID != "" {
		meta[basetypes.MetaCallSiteID] = fact.CallSiteID
	}
	if fact.OccurrenceID != "" {
		meta[basetypes.MetaOccurrenceID] = fact.OccurrenceID
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: fact.Caller, To: fact.CalleeNode, Kind: basetypes.EdgeCalls,
		Line: fact.CallLine, SourceCol: fact.CallCol, Origin: basetypes.OriginASTResolved,
		Classification: basetypes.TargetClassification{State: basetypes.ResolutionResolved},
		Meta:           meta}))
}

// filterGoCallOccurrence keeps a callable refinement on the exact nested call span.
func filterGoCallOccurrence(edges []*basetypes.Edge, siteID, occurrenceID string) []*basetypes.Edge {
	filtered := make([]*basetypes.Edge, 0, 1)
	for _, edge := range edges {
		if edge != nil && edge.Meta[basetypes.MetaCallSiteID] == siteID && edge.Meta[basetypes.MetaOccurrenceID] == occurrenceID {
			filtered = append(filtered, edge)
		}
	}
	return filtered
}

// emitGoReturnsTo emits a call result binding from a materialized fact.
func emitGoReturnsTo(fact basetypes.CallFact, result basetypes.CallResultFact, em *tsemitter.NodeEmitter) {
	toNode := em.Result.EndpointIdentity(result.Target)
	meta := fact.ResultMetadata(result)
	meta[basetypes.MetaReturnsToCall] = true
	meta[basetypes.MetaCallLine] = fact.CallLine
	meta[basetypes.MetaReturnPosition] = result.Position
	applyGoSemanticMeta(meta, fact.Semantic)
	source := fact.Callee
	if result.Source != "" {
		source = result.Source
	}
	endpoint := em.Result.EndpointIdentity(source)
	if endpoint.ID != "" && !endpoint.IsResolved && fact.CalleeNode.PkgName != "" {
		// Preserve the actual result obligation when an unresolved source cannot be persisted as a graph endpoint.
		source = fact.Caller
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: source, To: toNode, Kind: basetypes.EdgeReturnsTo, Line: fact.CallLine, SourceCol: fact.CallCol, Origin: basetypes.OriginASTInferred, Meta: meta})
	em.Result.AddEdge(edge)
}

// emitGoMaterializedValueFlow emits a basic value flow edge from a collected fact.
func emitGoMaterializedValueFlow(fact basetypes.AssignmentFact, em *tsemitter.NodeEmitter) {
	if fact.Source == "" || fact.Target == "" || fact.Source == fact.Target {
		return
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: fact.Source, To: em.Result.EndpointIdentity(fact.Target), Kind: basetypes.EdgeValueFlow, Line: fact.Line, SourceCol: fact.SourceCol, Meta: cloneGoFactMeta(fact.Meta)})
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
