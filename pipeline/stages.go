package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// StageID identifies a parser stage and is defined in basetypes for result reporting.
type StageID = basetypes.StageID

const (
	StageContracts       = basetypes.StageContracts
	StageStructuralFacts = basetypes.StageStructuralFacts
	StageBaseValueFlow   = basetypes.StageBaseValueFlow
	StageAPIFlow         = basetypes.StageAPIFlow
	StageValueFlow       = basetypes.StageValueFlow
	StageReturnsTo       = basetypes.StageReturnsTo
	StageClosures        = basetypes.StageClosures
	StageCalls           = basetypes.StageCalls
	StageSQL             = basetypes.StageSQL
	StagePubSub          = basetypes.StagePubSub
	StageObservability   = basetypes.StageObservability
	StageRoutes          = basetypes.StageRoutes
	StageWebSocket       = basetypes.StageWebSocket
	StageConfig          = basetypes.StageConfig
	StageFlags           = basetypes.StageFlags
	StageFramework       = basetypes.StageFramework
)

var optionalStageIDs = []StageID{
	StageContracts,
	StageStructuralFacts,
	StageAPIFlow,
	StageCalls,
	StageClosures,
	StageBaseValueFlow,
	StageReturnsTo,
	StageValueFlow,
	StageSQL,
	StagePubSub,
	StageObservability,
	StageRoutes,
	StageWebSocket,
	StageConfig,
	StageFlags,
	StageFramework,
}

// ContractProcessor emits external entrypoint and contract facts.
type ContractProcessor interface {
	ProcessContracts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// StructuralProcessor emits reads, writes, instantiation, and reference facts.
type StructuralProcessor interface {
	ProcessStructuralFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// APIFlowProcessor emits API contract and framework event observations.
type APIFlowProcessor interface {
	ProcessAPIFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// BaseValueFlowProcessor emits bounded assignment, argument, and return flow.
type BaseValueFlowProcessor interface {
	ProcessBaseValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// FullValueFlowProcessor emits complex value propagation.
type FullValueFlowProcessor interface {
	ProcessFullValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ReturnsToProcessor emits call return binding edges without full value propagation.
type ReturnsToProcessor interface {
	ProcessReturnsTo(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

type pipelineStage struct {
	id  StageID
	run func()
}
