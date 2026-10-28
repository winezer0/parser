// Package crashpool runs tree-sitter code parsing tasks in isolated subprocesses,
// preventing grammar parser issues (segfaults, OOM, hangs) from terminating the
// entire indexing pipeline.
//
// Mechanism:
// When a worker subprocess exits abnormally mid-parse, the main process detects the
// pipe disconnection, adds the problematic file to the quarantine list, and spawns
// a new worker to continue remaining tasks. A worker that times out is forcibly
// killed with the same handling. Go panics within the extractor are caught and
// returned as normal errors; the worker can be reused.
//
// Quarantined files are persisted and survive service restarts: marked files are
// skipped during parsing, and only get a retry when their content changes.
package crashpool

import (
	"encoding/gob"
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func init() {
	// Register custom types for gob serialization.
	// Since graph.Node and graph.Edge have Meta fields of interface type,
	// gob requires the concrete types stored in the interface to be registered
	// in advance. This is consistent with the persistence module's registration rules.
	gob.Register(map[string]any{})
	gob.Register([]any{})
	gob.Register([]string{})
	gob.Register([]int{})
	gob.Register([]map[string]string{})
	gob.Register([]map[string]any{})
}

// extractRequest is a single parsing task dispatched from the main process to a worker subprocess.
type extractRequest struct {
	Seq      uint64
	RelPath  string
	Language string
	Content  []byte
	Context  *basetypes.ParserContext
	Options  pipeline.ExtractOptions
}

// extractResponse is the single task response returned from a worker subprocess to the main process.
type extractResponse struct {
	Seq                  uint64
	Nodes                []*basetypes.Node
	Edges                []*basetypes.Edge
	PendingDataflowFacts []basetypes.DataflowFact
	ConstValues          []*basetypes.ConstValue
	ImportBindingFacts   []basetypes.ImportBindingFact
	Timing               basetypes.ExtractionTiming
	FullValueFlow        basetypes.FullValueFlowStats
	Quality              basetypes.FileQualitySummary
	ParseErrors          int
	HasParseErr          bool
	// Err: a normal error from the extractor, or the description of a caught panic.
	// Panicked: distinguishes a normal business error from a runtime panic
	// (a panic does not cause the worker process to exit).
	Err      string
	Panicked bool
}

// Result is the single-task execution result exposed to callers by the main process.
type Result struct {
	Nodes                []*basetypes.Node
	Edges                []*basetypes.Edge
	PendingDataflowFacts []basetypes.DataflowFact
	ConstValues          []*basetypes.ConstValue
	ImportBindingFacts   []basetypes.ImportBindingFact
	Timing               basetypes.ExtractionTiming
	FullValueFlow        basetypes.FullValueFlowStats
	Quality              basetypes.FileQualitySummary
	// PoolWait is the time spent waiting for an idle parser worker.
	PoolWait time.Duration
	// IPC is request/response transport overhead excluding parser execution time.
	IPC         time.Duration
	ParseErrors int
	HasParseErr bool
	// Crashed: the worker subprocess crashed, hung, or was killed by timeout
	// (segfault / OOM / forced kill / timeout). Such files should be quarantined
	// and skipped in subsequent parsing.
	Crashed bool
	// Panicked: the extractor triggered a panic that was caught; the file failed
	// to parse but the worker process remains alive.
	Panicked bool
	// Err: error details, covering crashes, panics, and normal business errors.
	Err string
}

// Bad reports whether the file failed to parse.
// Any of: process crash, code panic, or a non-empty error qualifies the file as
// abnormal and a candidate for quarantine.
func (r Result) Bad() bool { return r.Crashed || r.Panicked || r.Err != "" }
