package pipeline

import (
	"time"

	"github.com/winezer0/parser/basetypes"
	langreferences "github.com/winezer0/parser/languages/langutils/references"
	"github.com/winezer0/parser/modelutils/edgededup"
	"github.com/winezer0/parser/tsemitter"
)

type stageDescriptor struct {
	id       StageID
	supports func(NodeHandler) bool
	run      func(NodeHandler, []byte, *tsemitter.NodeEmitter, *basetypes.HandlerCtx)
}

var stageDescriptors = []stageDescriptor{
	{StageContracts, supportsContract, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(ContractProcessor).ProcessContracts(src, em, ctx)
	}},
	{StageStructuralFacts, supportsStructural, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(StructuralProcessor).ProcessStructuralFacts(src, em, ctx)
	}},
	{StageCalls, supportsCalls, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(CallProcessor).ProcessCalls(src, em, ctx)
	}},
	{StageClosures, supportsClosures, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(ClosureProcessor).ProcessClosures(src, em, ctx)
	}},
	{StageBaseValueFlow, supportsBaseValueFlow, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(BaseValueFlowProcessor).ProcessBaseValueFlow(src, em, ctx)
		emitReturnedCallableValues(h, src, em, ctx, false)
	}},
	{StageFullValueFlow, supportsFullValueFlow, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(FullValueFlowProcessor).ProcessFullValueFlow(src, em, ctx)
		langreferences.ResolveFileCaptureEndpoints(em)
		emitReturnedCallableValues(h, src, em, ctx, true)
		emitConservativeValues(em, ctx)
	}},
	{StageSQL, supportsSQL, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(SQLProcessor).ProcessSQL(src, em, ctx)
	}},
	{StagePubSub, supportsPubSub, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(PubSubProcessor).ProcessPubSub(src, em, ctx)
	}},
	{StageObservability, supportsObservability, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(ObservabilityProcessor).ProcessObservability(src, em, ctx)
	}},
	{StageRoutes, supportsRoutes, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(RouteProcessor).ProcessRoutes(src, em, ctx)
	}},
	{StageWebSocket, supportsWebSocket, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(WebSocketProcessor).ProcessWebSocket(src, em, ctx)
	}},
	{StageConfig, supportsConfig, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(ConfigProcessor).ProcessConfigKeys(src, em, ctx)
	}},
	{StageFlags, supportsFlags, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(FlagProcessor).ProcessFlags(src, em, ctx)
	}},
	{StageFramework, supportsFramework, func(h NodeHandler, src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
		h.(FrameworkProcessor).ProcessFramework(src, em, ctx)
	}},
}

// optionalStages assembles enabled stages from the single stage descriptor table.
func (p *ExtractPipeline) optionalStages(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx, facts *basetypes.FileFactIndexBuilder) []pipelineStage {
	stages := make([]pipelineStage, 0, len(stageDescriptors))
	for _, descriptor := range stageDescriptors {
		supported := descriptor.supports(p.handler)
		enabled := p.options.StageEnabled(descriptor.id)
		if supported && !enabled {
			stages = append(stages, pipelineStage{
				id: descriptor.id, status: basetypes.StageStatusSkipped,
				diagnostics: []basetypes.StageDiagnostic{{Code: basetypes.DiagnosticStageDisabled, Message: "stage disabled by extraction options"}},
			})
			continue
		}
		if !supported {
			if p.options.EnabledStages[descriptor.id] {
				stages = append(stages, pipelineStage{
					id: descriptor.id, status: basetypes.StageStatusUnsupported,
					diagnostics: []basetypes.StageDiagnostic{{Code: basetypes.DiagnosticStageUnsupported, Message: "requested stage is not supported by the language handler"}},
				})
			}
			continue
		}
		d := descriptor
		stages = append(stages, pipelineStage{id: d.id, status: basetypes.StageStatusSuccess, run: func() {
			d.run(p.handler, src, em, ctx)
			if d.id == StageClosures {
				langreferences.ResolveFileCaptureEndpoints(em)
				facts.Rebuild(em.Result, src)
			}
		}})
	}
	return stages
}

func stageDescriptorFor(stage StageID) (stageDescriptor, bool) {
	for _, descriptor := range stageDescriptors {
		if descriptor.id == stage {
			return descriptor, true
		}
	}
	return stageDescriptor{}, false
}

func supportsContract(h NodeHandler) bool      { _, ok := h.(ContractProcessor); return ok }
func supportsStructural(h NodeHandler) bool    { _, ok := h.(StructuralProcessor); return ok }
func supportsCalls(h NodeHandler) bool         { _, ok := h.(CallProcessor); return ok }
func supportsClosures(h NodeHandler) bool      { _, ok := h.(ClosureProcessor); return ok }
func supportsBaseValueFlow(h NodeHandler) bool { _, ok := h.(BaseValueFlowProcessor); return ok }
func supportsFullValueFlow(h NodeHandler) bool { _, ok := h.(FullValueFlowProcessor); return ok }
func supportsSQL(h NodeHandler) bool           { _, ok := h.(SQLProcessor); return ok }
func supportsPubSub(h NodeHandler) bool        { _, ok := h.(PubSubProcessor); return ok }
func supportsObservability(h NodeHandler) bool { _, ok := h.(ObservabilityProcessor); return ok }
func supportsRoutes(h NodeHandler) bool        { _, ok := h.(RouteProcessor); return ok }
func supportsWebSocket(h NodeHandler) bool     { _, ok := h.(WebSocketProcessor); return ok }
func supportsConfig(h NodeHandler) bool        { _, ok := h.(ConfigProcessor); return ok }
func supportsFlags(h NodeHandler) bool         { _, ok := h.(FlagProcessor); return ok }
func supportsFramework(h NodeHandler) bool     { _, ok := h.(FrameworkProcessor); return ok }

// runStages executes stages, updates facts, applies budgets, and records timing snapshots.
func runStages(stages []pipelineStage, timing *basetypes.ExtractionTiming, result *basetypes.ExtractionResult, options ExtractOptions, ctx *basetypes.HandlerCtx) {
	for _, stage := range stages {
		if stage.run == nil {
			result.Quality.AddStage(basetypes.StageReport{Stage: stage.id, Status: stage.status, Diagnostics: stage.diagnostics})
			continue
		}
		started := time.Now()
		beforeNodes := len(result.Nodes)
		beforeEdges := len(result.Edges)
		ctx.BeginStageDiagnostics()
		if stage.id == StageFullValueFlow {
			prepareFactsForFullValueFlow(result, ctx)
			result.BeginFullValueFlowBudget(options.MaxFullValueFlowEdges)
			result.FullValueFlow.ExecutedCandidateCount = fullValueFlowExecutionCount(result, ctx)
			if result.FullValueFlow.CandidateCount == 0 {
				result.FullValueFlow.CandidateCount = result.FullValueFlow.ExecutedCandidateCount
			}
		}
		stage.run()
		filterOutputModeCallResults(result)
		if stage.id == StageFullValueFlow {
			result.EndFullValueFlowBudget()
			limitNewValueFlowEdges(result, beforeEdges, options.MaxFullValueFlowEdges)
			result.FullValueFlow.ValueFlowEdgeCount = countNewValueFlowEdges(result.Edges, beforeEdges)
			result.FullValueFlow.BudgetRejectedEdgeCount = result.FullValueFlowBudgetRejected()
			result.FullValueFlow.EdgeBudgetHit = result.FullValueFlowBudgetHit()
		}
		elapsed := time.Since(started)
		timing.Record(stage.id, elapsed, len(result.Nodes), len(result.Edges))
		report := basetypes.StageReport{
			Stage: stage.id, Status: basetypes.StageStatusSuccess, Duration: elapsed,
			NodesEmitted: len(result.Nodes) - beforeNodes, EdgesEmitted: len(result.Edges) - beforeEdges,
		}
		if diagnostics := ctx.TakeStageDiagnostics(); len(diagnostics) > 0 {
			report.Status = basetypes.StageStatusPartial
			report.Diagnostics = append(report.Diagnostics, diagnostics...)
		}
		if stage.id == StageFullValueFlow {
			applyFullValueFlowQuality(&report, result.FullValueFlow, options.MaxFullValueFlowEdges)
		}
		result.Quality.AddStage(report)
	}
}

func applyFullValueFlowQuality(report *basetypes.StageReport, stats basetypes.FullValueFlowStats, edgeLimit int) {
	if report == nil {
		return
	}
	report.BudgetUsed = stats.ValueFlowEdgeCount
	report.BudgetLimit = edgeLimit
	if stats.CandidateBudgetHit {
		report.Status = basetypes.StageStatusPartial
		report.Truncated = true
		report.Diagnostics = append(report.Diagnostics, basetypes.StageDiagnostic{
			Code: basetypes.DiagnosticCandidateBudget, Message: "full value flow candidate budget exhausted", Count: stats.CandidateRejectedCount,
		})
	}
	if stats.ComplexityRejectedCount > 0 {
		report.Status = basetypes.StageStatusPartial
		report.Truncated = true
		report.Diagnostics = append(report.Diagnostics, basetypes.StageDiagnostic{
			Code: basetypes.DiagnosticComplexityBudget, Message: "full value flow complexity budget rejected candidates", Count: stats.ComplexityRejectedCount,
		})
	}
	if stats.EdgeBudgetHit {
		report.Status = basetypes.StageStatusPartial
		report.Truncated = true
		report.Diagnostics = append(report.Diagnostics, basetypes.StageDiagnostic{
			Code: basetypes.DiagnosticEdgeBudget, Message: "full value flow edge budget exhausted", Count: stats.BudgetRejectedEdgeCount,
		})
	}
}

// fullValueFlowExecutionCount counts the callables selected for this file's full-flow pass.
func fullValueFlowExecutionCount(result *basetypes.ExtractionResult, ctx *basetypes.HandlerCtx) int {
	if ctx != nil && len(ctx.FullValueFlowCandidates) > 0 {
		return selectedFullValueFlowCount(result, ctx)
	}
	if result == nil {
		return 0
	}
	if ctx != nil && (ctx.FullValueFlowMaxCandidates > 0 || ctx.FullValueFlowMaxComplexity > 0 || ctx.FullValueFlowMaxLoopDepth > 0 ||
		result.FullValueFlow.CandidateRejectedCount > 0 || result.FullValueFlow.ComplexityRejectedCount > 0) {
		return 0
	}
	callables := make(map[string]bool)
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindClosure) {
			callables[fullValueFlowCallableID(node)] = true
		}
	}
	return len(callables)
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
	if result == nil || ctx == nil || ctx.GetFlowFactBuilder() == nil || ctx.GetFlowFactBuilder().Collected {
		return
	}
	ctx.GetFlowFactBuilder().Rebuild(result.Edges)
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
	edgededup.Normalize(result)
}
