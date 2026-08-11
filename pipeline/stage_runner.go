package pipeline

import (
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func (p *ExtractPipeline) optionalStages(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) []pipelineStage {
	stages := make([]pipelineStage, 0, 11)
	appendStage := func(id StageID, run func()) {
		if p.options.StageEnabled(id) {
			stages = append(stages, pipelineStage{id: id, run: run})
		}
	}
	if processor, ok := p.handler.(APIFlowProcessor); ok {
		appendStage(StageAPIFlow, func() { processor.ProcessAPIFlow(src, em, ctx) })
	}
	if processor, ok := p.handler.(ValueFlowProcessor); ok {
		if p.options.StageEnabled(StageValueFlow) {
			appendStage(StageValueFlow, func() { processor.ProcessValueFlow(src, em, ctx) })
		} else if returnsProcessor, supportsReturns := p.handler.(ReturnsToProcessor); supportsReturns {
			appendStage(StageReturnsTo, func() { returnsProcessor.ProcessReturnsTo(src, em, ctx) })
		}
	} else if returnsProcessor, supportsReturns := p.handler.(ReturnsToProcessor); supportsReturns {
		appendStage(StageReturnsTo, func() { returnsProcessor.ProcessReturnsTo(src, em, ctx) })
	}
	p.appendStandardStages(appendStage, src, em, ctx)
	return stages
}

func runStages(stages []pipelineStage, timing *basetypes.ExtractionTiming) {
	for _, stage := range stages {
		started := time.Now()
		stage.run()
		timing.Record(stage.id, time.Since(started))
	}
}

func (p *ExtractPipeline) appendStandardStages(appendStage func(StageID, func()), src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx) {
	if processor, ok := p.handler.(ClosureProcessor); ok {
		appendStage(StageClosures, func() { processor.ProcessClosures(src, em, ctx) })
	}
	if processor, ok := p.handler.(CallProcessor); ok {
		appendStage(StageCalls, func() { processor.ProcessCalls(src, em, ctx) })
	}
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
