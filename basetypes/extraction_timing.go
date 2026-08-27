package basetypes

import "time"

// StageID identifies a stable stage in single-file extraction.
type StageID string

const (
	StageParse           StageID = "parse"
	StageExtractNodes    StageID = "extract_nodes"
	StageFinalize        StageID = "finalize"
	StageStructuralFacts StageID = "structural_facts"
	StageContracts       StageID = "contracts"
	StageBaseValueFlow   StageID = "base_value_flow"
	StageFullValueFlow   StageID = "full_value_flow"
	StageClosures        StageID = "closures"
	StageCalls           StageID = "calls"
	StageSQL             StageID = "sql"
	StagePubSub          StageID = "pubsub"
	StageObservability   StageID = "observability"
	StageRoutes          StageID = "routes"
	StageWebSocket       StageID = "websocket"
	StageConfig          StageID = "config"
	StageFlags           StageID = "flags"
	StageFramework       StageID = "framework"
)

// StageTiming records the elapsed time for one extraction stage.
type StageTiming struct {
	ID      StageID
	Elapsed time.Duration
	Nodes   int
	Edges   int
}

// ExtractionTiming records total extraction time and ordered stage timings.
type ExtractionTiming struct {
	Total  time.Duration
	Stages []StageTiming
}

// Record appends the elapsed time for a completed stage.
// id identifies the stage and elapsed is its duration.

// Record appends a completed stage timing and optional node/edge snapshots.
func (t *ExtractionTiming) Record(id StageID, elapsed time.Duration, snapshots ...int) {
	nodes, edges := 0, 0
	if len(snapshots) > 0 {
		nodes = snapshots[0]
	}
	if len(snapshots) > 1 {
		edges = snapshots[1]
	}
	t.Stages = append(t.Stages, StageTiming{ID: id, Elapsed: elapsed, Nodes: nodes, Edges: edges})
}
