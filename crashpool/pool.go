package crashpool

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"go.uber.org/zap"
)

// defaultRequestTimeout is the default timeout for a single parsing request.
// On timeout the worker is considered hung, forcibly terminated and restarted,
// with the same handling as a process crash. The value includes ample headroom:
// the built-in parse limit is 5 seconds, plus cold-start registry loading time.
const defaultRequestTimeout = 45 * time.Second

// Config configures the parsing task process pool.
type Config struct {
	// Argv is the command-line arguments for launching the worker subprocess.
	// In production, typically: main program path + "__parse-worker" identifier.
	Argv []string
	// Env is additional environment variables appended to each worker's inherited environment.
	Env []string
	// Workers is the number of worker subprocesses; the final value is guaranteed to be at least 1.
	Workers int
	// RequestTimeout is the timeout for a single parsing request.
	// When set to 0, the default value defaultRequestTimeout is used.
	RequestTimeout time.Duration
	// Logger is the diagnostic logger for process crashes, restarts, etc. May be nil.
	Logger *zap.Logger
	// ExtractOptions controls optional parser stages in each worker request.
	ExtractOptions pipeline.ExtractOptions
}

// Pool manages a fixed set of parsing worker subprocesses and dispatches parsing tasks.
// It supports concurrent use: Submit can be called from multiple goroutines simultaneously.
type Pool struct {
	cfg    Config           // Pool configuration.
	free   chan *procWorker // Channel of idle workers.
	mu     sync.Mutex       // Mutex protecting close state and other critical sections.
	closed bool             // Whether the pool has been closed.
	seq    atomic.Uint64    // Monotonically increasing request sequence number for matching requests to responses.

	spawns  atomic.Int64 // Total number of worker spawns (including restarts), for monitoring.
	crashes atomic.Int64 // Number of detected worker crashes, for monitoring.

	// consecutiveFailures tracks consecutive spawn failures to prevent
	// infinite retry loops when the environment is broken.
	consecutiveFailures atomic.Int64
}

// procWorker wraps one worker subprocess and its gob pipes.
type procWorker struct {
	cmd   *exec.Cmd
	enc   *gob.Encoder
	dec   *gob.Decoder
	stdin io.Closer
}

// NewPool creates and starts the configured number of parsing worker subprocesses,
// returning a ready pool instance. If all worker spawns fail, resources are cleaned
// up automatically with no resource leaks.
func NewPool(cfg Config) (*Pool, error) {
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	if len(cfg.Argv) == 0 {
		return nil, errors.New("crashpool: empty worker argv")
	}
	p := &Pool{cfg: cfg, free: make(chan *procWorker, cfg.Workers)}
	for i := 0; i < cfg.Workers; i++ {
		w, err := p.spawn()
		if err != nil {
			p.Close()
			return nil, fmt.Errorf("crashpool: spawn worker: %w", err)
		}
		p.free <- w
	}
	return p, nil
}

// Workers returns the configured number of workers.
func (p *Pool) Workers() int { return p.cfg.Workers }

// reqTimeout returns the effective deadline for each request.
func (p *Pool) reqTimeout() time.Duration {
	if p.cfg.RequestTimeout > 0 {
		return p.cfg.RequestTimeout
	}
	return defaultRequestTimeout
}

// Stats returns pool runtime statistics.
// Returns: total spawn count (including initial creation and crash restarts),
// and total crash count.
func (p *Pool) Stats() (spawns, crashes int64) {
	return p.spawns.Load(), p.crashes.Load()
}

// spawn starts a single parsing worker subprocess and returns the worker instance.
func (p *Pool) spawn() (*procWorker, error) {
	p.spawns.Add(1)
	cmd := exec.Command(p.cfg.Argv[0], p.cfg.Argv[1:]...) //nolint:gosec // argv is internal, not user-derived
	cmd.Stderr = os.Stderr
	if len(p.cfg.Env) > 0 {
		cmd.Env = append(os.Environ(), p.cfg.Env...)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, err
	}
	return &procWorker{
		cmd:   cmd,
		enc:   gob.NewEncoder(stdin),
		dec:   gob.NewDecoder(stdout),
		stdin: stdin,
	}, nil
}

// kill forcibly terminates a worker subprocess and reaps resources to avoid zombies.
func (w *procWorker) kill() {
	if w == nil || w.cmd == nil {
		return
	}
	_ = w.stdin.Close()
	if w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
	}
	_ = w.cmd.Wait()
}

// roundTrip sends a parsing request and reads the matching response.
// Any pipe I/O error is treated as an abnormal subprocess exit.
func (w *procWorker) roundTrip(req *extractRequest, resp *extractResponse) error {
	if err := w.enc.Encode(req); err != nil {
		return err
	}
	if err := w.dec.Decode(resp); err != nil {
		return err
	}
	if resp.Seq != req.Seq {
		return fmt.Errorf("crashpool: response seq %d != request seq %d", resp.Seq, req.Seq)
	}
	return nil
}

// Submit dispatches a single file parsing task to a worker subprocess.
// It blocks waiting for an idle worker and completes one request-response exchange
// within the configured timeout. If the worker crashes or times out, it is destroyed
// and replaced; the Result.Crashed flag marks the failure. The pool always maintains
// the configured number of workers, so callers can submit tasks continuously.
func (p *Pool) Submit(relPath, language string, content []byte, pc *basetypes.ParserContext) Result {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return Result{Err: "crashpool: pool is closed"}
	}

	waitStarted := time.Now()
	w, ok := <-p.free
	poolWait := time.Since(waitStarted)
	if !ok {
		return Result{Err: "crashpool: pool is closed", PoolWait: poolWait}
	}

	req := extractRequest{
		Seq:      p.seq.Add(1),
		RelPath:  relPath,
		Language: language,
		Content:  content,
		Context:  pc,
		Options:  p.cfg.ExtractOptions,
	}
	var resp extractResponse
	done := make(chan error, 1)
	roundTripStarted := time.Now()
	go func() { done <- w.roundTrip(&req, &resp) }()

	timeout := p.reqTimeout()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case err := <-done:
		if err != nil {
			result := p.replace(w, "parser worker crashed: "+err.Error())
			result.PoolWait = poolWait
			return result
		}
		p.free <- w
		ipc := time.Since(roundTripStarted) - resp.Timing.Total
		if ipc < 0 {
			ipc = 0
		}
		if resp.Panicked {
			return Result{Panicked: true, Err: resp.Err, PoolWait: poolWait, IPC: ipc}
		}
		return Result{
			Nodes:       resp.Nodes,
			Edges:       resp.Edges,
			Timing:      resp.Timing,
			PoolWait:    poolWait,
			IPC:         ipc,
			ParseErrors: resp.ParseErrors,
			HasParseErr: resp.HasParseErr,
			Err:         resp.Err,
		}
	case <-timer.C:
		// Worker has timed out and is considered hung; forcibly terminate it.
		// After killing the process, the goroutine doing the read/write exchange exits
		// due to decode failure, unblocking and writing the result to the done channel.
		result := p.replace(w, fmt.Sprintf("parser worker timed out after %s on %s", timeout, relPath))
		result.PoolWait = poolWait
		return result
	}
}

// replace handles a failed worker: terminates the crashed/hung old process, spawns
// a replacement, puts it back into the idle channel, and records the crash event.
// The idle channel always maintains the configured worker count so Submit never deadlocks.
// If spawning a replacement fails, the dead worker is temporarily returned to the channel
// so the next Submit attempt triggers another rebuild.
func (p *Pool) replace(dead *procWorker, reason string) Result {
	p.crashes.Add(1)
	dead.kill()
	if p.cfg.Logger != nil {
		p.cfg.Logger.Warn("crashpool: worker died, respawning", zap.String("reason", reason))
	}

	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		// Don't respawn into a closed pool; the free slot is gone but
		// no further Submit will read it.
		return Result{Crashed: true, Err: reason}
	}

	fresh, err := p.spawn()
	// Circuit breaker: if too many consecutive failures, stop retrying.
	const maxConsecutiveFailures = 10
	if p.consecutiveFailures.Load() >= maxConsecutiveFailures {
		if p.cfg.Logger != nil {
			p.cfg.Logger.Error("crashpool: too many consecutive failures, not respawning",
				zap.Int64("consecutiveFailures", p.consecutiveFailures.Load()),
			)
		}
		return Result{Crashed: true, Err: reason + " (circuit breaker: too many consecutive failures)"}
	}

	if err != nil {
		if p.cfg.Logger != nil {
			p.cfg.Logger.Error("crashpool: respawn failed; reusing dead slot", zap.Error(err))
		}
		// Put the dead process back to maintain channel balance.
		// It will fail fast on the next task, triggering another rebuild.
		p.free <- dead
		return Result{Crashed: true, Err: reason + " (respawn failed: " + err.Error() + ")"}
	}
	p.free <- fresh

	// Success - reset the failure counter.
	p.consecutiveFailures.Store(0)
	return Result{Crashed: true, Err: reason}
}

// Close shuts down the pool and terminates all worker subprocesses.
// Safe to call multiple times; repeated calls have no side effects.
func (p *Pool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	// Clean up all workers in the idle channel one by one.
	// Workers currently processing tasks return to the idle queue when done, and are
	// eventually reaped by the system on program exit.
	// In normal usage, Close is called only after all parsing tasks have completed.
	for i := 0; i < p.cfg.Workers; i++ {
		select {
		case w := <-p.free:
			w.kill()
		default:
		}
	}
}
