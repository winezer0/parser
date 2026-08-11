package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// StageID 是解析阶段标识，定义在 basetypes 以供结果结构返回。
type StageID = basetypes.StageID

const (
	StageAPIFlow       = basetypes.StageAPIFlow
	StageValueFlow     = basetypes.StageValueFlow
	StageReturnsTo     = basetypes.StageReturnsTo
	StageClosures      = basetypes.StageClosures
	StageCalls         = basetypes.StageCalls
	StageSQL           = basetypes.StageSQL
	StagePubSub        = basetypes.StagePubSub
	StageObservability = basetypes.StageObservability
	StageRoutes        = basetypes.StageRoutes
	StageWebSocket     = basetypes.StageWebSocket
	StageConfig        = basetypes.StageConfig
	StageFlags         = basetypes.StageFlags
	StageFramework     = basetypes.StageFramework
)

// APIFlowProcessor 发射 API 契约和框架事件所需的轻量事实。
type APIFlowProcessor interface {
	ProcessAPIFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ValueFlowProcessor 发射参数、返回值和局部变量传播边。
type ValueFlowProcessor interface {
	ProcessValueFlow(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

// ReturnsToProcessor emits call return binding edges without full value propagation.
type ReturnsToProcessor interface {
	ProcessReturnsTo(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx)
}

type pipelineStage struct {
	id  StageID
	run func()
}
