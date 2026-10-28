package crashpool

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsmgr"
)

const testWorkerEnv = "GORTEX_CRASHPOOL_TESTWORKER"

// TestWorkerRejectsMalformedTransport verifies clean EOF and malformed request handling in process.
func TestWorkerRejectsMalformedTransport(t *testing.T) {
	require.NoError(t, RunWorker(bytes.NewReader(nil), io.Discard))
	require.Error(t, RunWorker(strings.NewReader("invalid gob"), io.Discard))
}

// TestMain lets the test binary re-execute itself as a worker
// subprocess: a Pool spawned with Argv={os.Args[0]} and the env var set
// runs one of the helper workers below instead of the test suite.
func TestMain(m *testing.M) {
	switch os.Getenv(testWorkerEnv) {
	case "real":
		_ = RunWorker(os.Stdin, os.Stdout)
		os.Exit(0)
	case "crash":
		testCrashWorker()
		os.Exit(0)
	case "slow":
		testSlowWorker()
		os.Exit(0)
	default:
		os.Exit(m.Run())
	}
}

// mockExtractor is a minimal parser.Extractor for worker tests.
type mockExtractor struct {
	lang   string
	exts   []string
	nodes  int
	panics bool
}

func (m *mockExtractor) Language() string     { return m.lang }
func (m *mockExtractor) Extensions() []string { return m.exts }
func (m *mockExtractor) Extract(filePath string, src []byte, pc *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	if m.panics {
		panic("mock extractor boom")
	}
	result := &basetypes.ExtractionResult{}
	nodes := make([]*basetypes.Node, m.nodes)
	for i := range nodes {
		name := fmt.Sprintf("n%d", i)
		nodes[i] = &basetypes.Node{
			ID:       basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, FilePath: filePath, Language: m.lang, IsResolved: true}.ToNodeID(),
			Kind:     basetypes.KindFunction,
			Name:     name,
			Language: m.lang,
		}
		basetypes.ApplyParserContextToNode(nodes[i], pc)
		result.AddNode(nodes[i])
	}
	return result, nil
}

func mockRegistry() *tsmgr.Registry {
	reg := tsmgr.NewRegistry()
	reg.Register(&mockExtractor{lang: "mock", exts: []string{".mock"}, nodes: 2})
	reg.Register(&mockExtractor{lang: "mockpanic", exts: []string{".mp"}, panics: true})
	return reg
}

// testCrashWorker serves mock extractions but hard-exits on any file
// whose path contains "BOOM" — simulating a SIGSEGV mid-parse.
func testCrashWorker() {
	reg := mockRegistry()
	dec := gob.NewDecoder(os.Stdin)
	enc := gob.NewEncoder(os.Stdout)
	for {
		var req extractRequest
		if dec.Decode(&req) != nil {
			return
		}
		if strings.Contains(req.RelPath, "BOOM") {
			os.Exit(99)
		}
		resp := serveOne(reg, req)
		if enc.Encode(&resp) != nil {
			return
		}
	}
}

// testSlowWorker sleeps before every response — used to exercise the
// per-request timeout.
func testSlowWorker() {
	dec := gob.NewDecoder(os.Stdin)
	enc := gob.NewEncoder(os.Stdout)
	for {
		var req extractRequest
		if dec.Decode(&req) != nil {
			return
		}
		time.Sleep(3 * time.Second)
		if enc.Encode(&extractResponse{Seq: req.Seq}) != nil {
			return
		}
	}
}

func newTestPool(t *testing.T, mode string, cfg Config) *Pool {
	t.Helper()
	cfg.Argv = []string{os.Args[0]}
	cfg.Env = []string{testWorkerEnv + "=" + mode}
	if cfg.Workers == 0 {
		cfg.Workers = 2
	}
	p, err := NewPool(cfg)
	require.NoError(t, err)
	t.Cleanup(p.Close)
	return p
}

func TestServeOne_Normal(t *testing.T) {
	resp := serveOne(mockRegistry(), extractRequest{Seq: 1, RelPath: "x.mock", Language: "mock"})
	require.Equal(t, uint64(1), resp.Seq)
	require.False(t, resp.Panicked)
	require.Empty(t, resp.Err)
	require.Len(t, resp.Nodes, 2)
}

func TestServeOne_PanicRecovered(t *testing.T) {
	resp := serveOne(mockRegistry(), extractRequest{Seq: 7, RelPath: "x.mp", Language: "mockpanic"})
	require.Equal(t, uint64(7), resp.Seq)
	require.True(t, resp.Panicked)
	require.Contains(t, resp.Err, "boom")
	require.Nil(t, resp.Nodes)
}

func TestServeOne_NoExtractor(t *testing.T) {
	resp := serveOne(mockRegistry(), extractRequest{Seq: 1, Language: "nonesuch"})
	require.Contains(t, resp.Err, "no extractor")
}

func TestServeOne_PassesParserContext(t *testing.T) {
	pc := &basetypes.ParserContext{Workspace: &basetypes.WorkspaceContext{
		RepoPrefix:  "repo-a",
		WorkspaceID: "ws-1",
		ProjectID:   "proj-1",
	}}
	resp := serveOne(mockRegistry(), extractRequest{Seq: 2, RelPath: "x.mock", Language: "mock", Context: pc})
	require.Empty(t, resp.Err)
	require.Len(t, resp.Nodes, 2)
	require.Equal(t, "repo-a", resp.Nodes[0].RepoPrefix)
	require.Equal(t, "ws-1", resp.Nodes[0].WorkspaceID)
	require.Equal(t, "proj-1", resp.Nodes[0].ProjectID)
}

func TestPool_NormalExtraction(t *testing.T) {
	p := newTestPool(t, "real", Config{Workers: 2})
	res := p.Submit("main.go", "go", []byte("package main\n\nfunc Hello() {}\n"), nil)
	require.False(t, res.Bad(), "unexpected failure: %s", res.Err)
	require.NotEmpty(t, res.Nodes)
	require.NotEmpty(t, res.Timing.Stages)
	require.Positive(t, res.Timing.Total)
	require.Equal(t, basetypes.StageStatusSuccess, res.Quality.OverallStatus)
	require.NotEmpty(t, res.Quality.StageReports)
	require.GreaterOrEqual(t, res.PoolWait, time.Duration(0))
	require.GreaterOrEqual(t, res.IPC, time.Duration(0))
}

// TestPoolPreservesSidecarFacts compares direct extraction with the actual subprocess transport.
func TestPoolPreservesSidecarFacts(t *testing.T) {
	pool := newTestPool(t, "real", Config{Workers: 1})
	reg := tsmgr.NewRegistry()
	reg.RegisterAll()
	defer reg.Close()
	source := []byte("package app\nimport \"fmt\"\nconst Route = \"/items\"\nfunc Run() { fmt.Println(Route) }\n")
	ext, ok := reg.GetByLanguage(basetypes.LanguageGo)
	require.True(t, ok)
	direct, err := ext.Extract("routes.go", source, nil)
	require.NoError(t, err)
	if direct.Tree != nil {
		defer direct.Tree.Release()
	}
	isolated := pool.Submit("routes.go", basetypes.LanguageGo, source, nil)
	require.False(t, isolated.Bad(), isolated.Err)
	require.NotEmpty(t, direct.ConstValues)
	require.NotEmpty(t, direct.ImportBindingFacts)
	require.Equal(t, direct.ConstValues, isolated.ConstValues)
	require.Equal(t, direct.ImportBindingFacts, isolated.ImportBindingFacts)
}

func TestServeOne_AppliesStageOptions(t *testing.T) {
	reg := tsmgr.NewRegistry()
	reg.RegisterAll()
	request := extractRequest{
		Seq:      1,
		RelPath:  "main.go",
		Language: "go",
		Content: []byte(`package main
func Source() string { return "value" }
func Run() { value := Source(); _ = value }
`),
		Options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{
			pipeline.StageFullValueFlow: true,
		}},
	}
	response := serveOne(reg, request)
	require.Empty(t, response.Err)
	for _, edge := range response.Edges {
		require.NotEqual(t, basetypes.EdgeValueFlow, edge.Kind)
	}
}

func TestPool_SubmitPassesParserContext(t *testing.T) {
	p := newTestPool(t, "crash", Config{Workers: 1})
	pc := &basetypes.ParserContext{Workspace: &basetypes.WorkspaceContext{
		RepoPrefix:  "repo-a",
		WorkspaceID: "ws-1",
		ProjectID:   "proj-1",
	}}
	res := p.Submit("a.mock", "mock", []byte("x"), pc)
	require.False(t, res.Bad(), "unexpected failure: %s", res.Err)
	require.Len(t, res.Nodes, 2)
	require.Equal(t, "repo-a", res.Nodes[0].RepoPrefix)
	require.Equal(t, "ws-1", res.Nodes[0].WorkspaceID)
	require.Equal(t, "proj-1", res.Nodes[0].ProjectID)
}

// TestPool_CrashIsolation is the headline guarantee: a worker that dies
// mid-parse is detected, the file is reported crashed, and the pool
// respawns so every other file still indexes.
func TestPool_CrashIsolation(t *testing.T) {
	p := newTestPool(t, "crash", Config{Workers: 2})

	ok := p.Submit("a.mock", "mock", []byte("x"), nil)
	require.False(t, ok.Bad())
	require.Len(t, ok.Nodes, 2)

	bad := p.Submit("dir/BOOM.mock", "mock", []byte("x"), nil)
	require.True(t, bad.Crashed)
	require.True(t, bad.Bad())
	require.Contains(t, bad.Err, "crashed")

	for i := 0; i < 8; i++ {
		r := p.Submit(fmt.Sprintf("after%d.mock", i), "mock", []byte("x"), nil)
		require.False(t, r.Bad(), "submit %d after crash failed: %s", i, r.Err)
		require.Len(t, r.Nodes, 2)
	}

	spawns, crashes := p.Stats()
	require.GreaterOrEqual(t, crashes, int64(1))
	require.GreaterOrEqual(t, spawns, int64(3))
}

func TestPool_RespawnCircuitBreakerDoesNotReuseDeadWorker(t *testing.T) {
	p := newTestPool(t, "crash", Config{Workers: 1})
	p.spawnFn = func() (*procWorker, error) {
		return nil, errors.New("injected spawn failure")
	}

	result := p.Submit("BOOM.mock", "mock", []byte("x"), nil)
	require.True(t, result.Crashed)
	require.Contains(t, result.Err, "circuit breaker")
	require.Equal(t, maxConsecutiveFailures, p.consecutiveFailures.Load())

	done := make(chan Result, 1)
	go func() { done <- p.Submit("next.mock", "mock", []byte("x"), nil) }()
	select {
	case result = <-done:
		require.Contains(t, result.Err, "capacity unavailable")
	case <-time.After(time.Second):
		t.Fatal("submit blocked after respawn circuit breaker")
	}
}

func TestPool_CloseInterruptsActiveSubmit(t *testing.T) {
	p := newTestPool(t, "slow", Config{Workers: 1, RequestTimeout: 10 * time.Second})
	resultCh := make(chan Result, 1)
	go func() { resultCh <- p.Submit("slow.mock", "mock", []byte("x"), nil) }()
	time.Sleep(100 * time.Millisecond)
	p.Close()
	select {
	case result := <-resultCh:
		require.NotEmpty(t, result.Err)
	case <-time.After(2 * time.Second):
		t.Fatal("active submit did not return after pool close")
	}
}

func TestPool_PanicSurvivesWorker(t *testing.T) {
	p := newTestPool(t, "crash", Config{Workers: 1})

	bad := p.Submit("p.mp", "mockpanic", []byte("x"), nil)
	require.True(t, bad.Panicked)
	require.False(t, bad.Crashed)
}
