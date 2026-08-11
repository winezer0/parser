package basetypes

import "time"

// StageID 标识单文件解析中的一个稳定执行阶段。
type StageID string

const (
	StageParse         StageID = "parse"
	StageExtractNodes  StageID = "extract_nodes"
	StageFinalize      StageID = "finalize"
	StageAPIFlow       StageID = "api_flow"
	StageValueFlow     StageID = "value_flow"
	StageReturnsTo     StageID = "returns_to"
	StageClosures      StageID = "closures"
	StageCalls         StageID = "calls"
	StageSQL           StageID = "sql"
	StagePubSub        StageID = "pubsub"
	StageObservability StageID = "observability"
	StageRoutes        StageID = "routes"
	StageWebSocket     StageID = "websocket"
	StageConfig        StageID = "config"
	StageFlags         StageID = "flags"
	StageFramework     StageID = "framework"
)

// StageTiming 记录单个解析阶段的执行耗时。
type StageTiming struct {
	ID      StageID
	Elapsed time.Duration
}

// ExtractionTiming 记录单文件解析的总耗时和按执行顺序排列的阶段耗时。
type ExtractionTiming struct {
	Total  time.Duration
	Stages []StageTiming
}

// Record 追加一个已完成阶段的耗时记录。
// id 为阶段标识，elapsed 为该阶段的执行耗时。
func (t *ExtractionTiming) Record(id StageID, elapsed time.Duration) {
	t.Stages = append(t.Stages, StageTiming{ID: id, Elapsed: elapsed})
}
