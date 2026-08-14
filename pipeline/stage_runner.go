package pipeline

import (
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// optionalStages assembles the enabled post-extraction stages in execution order.
func (p *ExtractPipeline) optionalStages(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) []pipelineStage {
	stages := make([]pipelineStage, 0, 14)
	appendStage := func(id StageID, run func()) {
		if p.options.StageEnabled(id) {
			stages = append(stages, pipelineStage{id: id, run: run})
		}
	}
	if processor, ok := p.handler.(ContractProcessor); ok {
		appendStage(StageContracts, func() { processor.ProcessContracts(src, em, ctx) })
	}
	if processor, ok := p.handler.(StructuralProcessor); ok {
		appendStage(StageStructuralFacts, func() { processor.ProcessStructuralFacts(src, em, ctx) })
	}
	if processor, ok := p.handler.(APIFlowProcessor); ok {
		appendStage(StageAPIFlow, func() { processor.ProcessAPIFlow(src, em, ctx) })
	}
	p.appendCallStage(appendStage, src, em, ctx)
	p.appendClosureStage(appendStage, src, em, ctx)
	if processor, ok := p.handler.(BaseValueFlowProcessor); ok {
		appendStage(StageBaseValueFlow, func() { processor.ProcessBaseValueFlow(src, em, ctx) })
	}
	if p.options.StageEnabled(StageFullValueFlow) {
		if processor, ok := p.handler.(FullValueFlowProcessor); ok {
			appendStage(StageFullValueFlow, func() { processor.ProcessFullValueFlow(src, em, ctx) })
		}
	}
	p.appendNonCallStages(appendStage, src, em, ctx)
	return stages
}

// runStages executes stages, updates facts, applies budgets, and records timing snapshots.
func runStages(stages []pipelineStage, timing *basetypes.ExtractionTiming, result *basetypes.ExtractionResult, options ExtractOptions, ctx *basetypes.HandlerCtx) {
	for _, stage := range stages {
		started := time.Now()
		beforeEdges := len(result.Edges)
		if stage.id == StageFullValueFlow {
			prepareFactsForFullValueFlow(result, ctx)
			result.BeginFullValueFlowBudget(options.MaxFullValueFlowEdges)
			result.FullValueFlow.ExecutedCandidateCount = fullValueFlowExecutionCount(result, ctx)
			result.FullValueFlow.CandidateCount = result.FullValueFlow.ExecutedCandidateCount
		}
		stage.run()
		if stage.id == StageFullValueFlow {
			result.EndFullValueFlowBudget()
			limitNewValueFlowEdges(result, beforeEdges, options.MaxFullValueFlowEdges)
			result.FullValueFlow.ValueFlowEdgeCount = countNewValueFlowEdges(result.Edges, beforeEdges)
			result.FullValueFlow.BudgetRejectedEdgeCount = result.FullValueFlowBudgetRejected()
			result.FullValueFlow.EdgeBudgetHit = result.FullValueFlowBudgetHit()
		}
		timing.Record(stage.id, time.Since(started), len(result.Nodes), len(result.Edges))
	}
}

// fullValueFlowExecutionCount counts the callables selected for this file's full-flow pass.
func fullValueFlowExecutionCount(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) int {
	if ctx != nil && len(ctx.FullValueFlowCandidates) > 0 {
		return len(ctx.FullValueFlowCandidates)
	}
	if result == nil {
		return 0
	}
	if result.FileAnalysisIndex != nil {
		return len(result.FileAnalysisIndex.FunctionNodes)
	}
	count := 0
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
			count++
		}
	}
	return count
}

// countNewValueFlowEdges counts value-flow edges appended after a stage snapshot.
func countNewValueFlowEdges(edges []*basetypes.Edge, before int) int {
	if before < 0 || before > len(edges) {
		before = len(edges)
	}
	count := 0
	for _, edge := range edges[before:] {
		if edge != nil && edge.Kind == basetypes.EdgeValueFlow {
			count++
		}
	}
	return count
}

// prepareFactsForFullValueFlow rebuilds facts only when BaseValueFlow did not collect them.
func prepareFactsForFullValueFlow(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) {
	if result == nil || ctx == nil || ctx.Facts == nil || ctx.Facts.Collected {
		return
	}
	ctx.Facts.Rebuild(result.Edges)
}

// limitNewValueFlowEdges retains at most the configured number of new value-flow edges.
func limitNewValueFlowEdges(result *basetypes.ExtractionResult, before, limit int) {
	if result == nil || limit <= 0 || before >= len(result.Edges) {
		return
	}
	kept := 0
	out := result.Edges[:before]
	for _, edge := range result.Edges[before:] {
		if edge != nil && edge.Kind == basetypes.EdgeValueFlow {
			if kept >= limit {
				continue
			}
			kept++
		}
		out = append(out, edge)
	}
	result.Edges = out
}

// appendCallStage adds the call-processing stage when supported by the handler.
func (p *ExtractPipeline) appendCallStage(appendStage func(StageID, func()), src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if processor, ok := p.handler.(CallProcessor); ok {
		appendStage(StageCalls, func() { processor.ProcessCalls(src, em, ctx) })
	}
}

// appendClosureStage adds the closure-processing stage when supported by the handler.
func (p *ExtractPipeline) appendClosureStage(appendStage func(StageID, func()), src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if processor, ok := p.handler.(ClosureProcessor); ok {
		appendStage(StageClosures, func() { processor.ProcessClosures(src, em, ctx) })
	}
}

// appendNonCallStages adds independent framework and semantic stages.
func (p *ExtractPipeline) appendNonCallStages(appendStage func(StageID, func()), src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if processor, ok := p.handler.(SQLProcessor); ok {
		appendStage(StageSQL, func() { processor.ProcessSQL(src, em, ctx) })
	}
	if processor, ok := p.handler.(PubSubProcessor); ok {
		appendStage(StagePubSub, func() { processor.ProcessPubSub(src, em, ctx) })
	}
	if processor, ok := p.handler.(ObservabilityProcessor); ok {
		appendStage(StageObservability, func() { processor.ProcessObservability(src, em, ctx) })
	}
	if processor, ok := p.handler.(RouteProcessor); ok {
		appendStage(StageRoutes, func() { processor.ProcessRoutes(src, em, ctx) })
	}
	if processor, ok := p.handler.(WebSocketProcessor); ok {
		appendStage(StageWebSocket, func() { processor.ProcessWebSocket(src, em, ctx) })
	}
	if processor, ok := p.handler.(ConfigProcessor); ok {
		appendStage(StageConfig, func() { processor.ProcessConfigKeys(src, em, ctx) })
	}
	if processor, ok := p.handler.(FlagProcessor); ok {
		appendStage(StageFlags, func() { processor.ProcessFlags(src, em, ctx) })
	}
	if processor, ok := p.handler.(FrameworkProcessor); ok {
		appendStage(StageFramework, func() { processor.ProcessFramework(src, em, ctx) })
	}
}
