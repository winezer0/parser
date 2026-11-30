package crashpool

import (
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"github.com/winezer0/processkit/processrunner"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// defaultRequestTimeout is the default timeout for a single parsing request.
// On timeout the worker is considered hung, forcibly terminated and restarted,
// with the same handling as a process crash. The value includes ample headroom:
// the built-in parse limit is 5 seconds, plus cold-start registry loading time.
const defaultRequestTimeout = 45 * time.Second

const maxConsecutiveFailures int64 = 10

const workerCleanupFailureMessage = "parser worker cleanup failed"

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
	Logger *slog.Logger
	// ExtractOptions controls optional parser stages in each worker request.
	ExtractOptions pipeline.ExtractOptions
}

// Pool manages a fixed set of parsing worker subprocesses and dispatches parsing tasks.
// It supports concurrent use: Submit can be called from multiple goroutines simultaneously.
type Pool struct {
	cfg             Config           // Pool configuration.
	free            chan *procWorker // Channel of idle workers.
	done            chan struct{}    // Closed when the pool stops accepting work.
	mu              sync.Mutex       // Mutex protecting close state and other critical sections.
	closed          bool             // Whether the pool has been closed.
	closeDone       chan struct{}
	replacements    sync.WaitGroup
	seq             atomic.Uint64 // Monotonically increasing request sequence number for matching requests to responses.
	active          map[*procWorker]struct{}
	workers         map[*procWorker]struct{}
	unavailable     chan struct{} // Closed when a worker slot cannot be rebuilt.
	unavailableOnce sync.Once
	spawnFn         func() (*procWorker, error)

	spawns  atomic.Int64 // Total number of worker spawns (including restarts), for monitoring.
	crashes atomic.Int64 // Number of detected worker crashes, for monitoring.

	// consecutiveFailures tracks consecutive spawn failures to prevent
	// infinite retry loops when the environment is broken.
	consecutiveFailures atomic.Int64
}

// procWorker wraps one worker subprocess and its gob pipes.
type procWorker struct {
	mu     sync.Mutex
	handle *processrunner.Handle
	enc    *gob.Encoder
	dec    *gob.Decoder
	stdin  io.Closer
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
	p := &Pool{
		cfg:         cfg,
		free:        make(chan *procWorker, cfg.Workers),
		done:        make(chan struct{}),
		closeDone:   make(chan struct{}),
		active:      make(map[*procWorker]struct{}, cfg.Workers),
		workers:     make(map[*procWorker]struct{}, cfg.Workers),
		unavailable: make(chan struct{}),
	}
	p.spawnFn = p.spawn
	for i := 0; i < cfg.Workers; i++ {
		w, err := p.spawnFn()
		if err != nil {
			p.Close()
			return nil, fmt.Errorf("crashpool: spawn worker: %w", err)
		}
		p.workers[w] = struct{}{}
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
	env, err := processrunner.ParseEnvironment(p.cfg.Env)
	if err != nil {
		return nil, err
	}
	handle, streams, err := processrunner.StartStdio(context.Background(), processrunner.Invocation{
		Binary: p.cfg.Argv[0], Args: p.cfg.Argv[1:], Environment: env, Stderr: os.Stderr,
	})
	if err != nil {
		return nil, err
	}
	return &procWorker{handle: handle, enc: gob.NewEncoder(streams.Stdin), dec: gob.NewDecoder(streams.Stdout), stdin: streams.Stdin}, nil
}

// kill joins tree cleanup before releasing a worker slot.
func (w *procWorker) kill() {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.handle == nil {
		return
	}
	_ = w.stdin.Close()
	w.handle.Stop()
	_, err := w.handle.Wait(context.Background())
	if cleanup := w.handle.CleanupError(); cleanup != nil {
		slog.Error(workerCleanupFailureMessage, "error", errors.Join(err, cleanup))
	}
	w.handle = nil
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
	var w *procWorker
	select {
	case w = <-p.free:
	case <-p.done:
		return Result{Err: "crashpool: pool is closed", PoolWait: time.Since(waitStarted)}
	case <-p.unavailable:
		return Result{Err: "crashpool: worker capacity unavailable", PoolWait: time.Since(waitStarted)}
	}
	poolWait := time.Since(waitStarted)
	if w == nil {
		return Result{Err: "crashpool: worker capacity unavailable", PoolWait: poolWait}
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		w.kill()
		return Result{Err: "crashpool: pool is closed", PoolWait: poolWait}
	}
	p.active[w] = struct{}{}
	p.mu.Unlock()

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
		p.release(w)
		ipc := time.Since(roundTripStarted) - resp.Timing.Total
		if ipc < 0 {
			ipc = 0
		}
		if resp.Panicked {
			return Result{Panicked: true, Err: resp.Err, PoolWait: poolWait, IPC: ipc}
		}
		return Result{
			Nodes:                resp.Nodes,
			Edges:                resp.Edges,
			PendingDataflowFacts: resp.PendingDataflowFacts,
			ConstValues:          resp.ConstValues,
			ImportBindingFacts:   resp.ImportBindingFacts,
			Timing:               resp.Timing,
			FullValueFlow:        resp.FullValueFlow,
			Quality:              resp.Quality,
			PoolWait:             poolWait,
			IPC:                  ipc,
			ParseErrors:          resp.ParseErrors,
			HasParseErr:          resp.HasParseErr,
			Err:                  resp.Err,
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

// replace handles a failed worker, retries replacement within the circuit-breaker budget,
// and marks the pool unavailable when the worker slot cannot be rebuilt.
func (p *Pool) replace(dead *procWorker, reason string) Result {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		dead.kill()
		return Result{Crashed: true, Err: reason}
	}
	p.replacements.Add(1)
	p.mu.Unlock()
	defer p.replacements.Done()
	p.crashes.Add(1)
	dead.kill()
	if p.cfg.Logger != nil {
		p.cfg.Logger.Warn("crashpool: worker died, respawning", slog.String("reason", reason))
	}

	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		// Don't respawn into a closed pool; the free slot is gone but
		// no further Submit will read it.
		return Result{Crashed: true, Err: reason}
	}

	p.mu.Lock()
	delete(p.active, dead)
	delete(p.workers, dead)
	closed = p.closed
	p.mu.Unlock()
	if closed {
		return Result{Crashed: true, Err: reason}
	}

	var (
		fresh *procWorker
		err   error
	)
	for attempt := int64(0); attempt < maxConsecutiveFailures; attempt++ {
		p.mu.Lock()
		closed = p.closed
		p.mu.Unlock()
		if closed {
			return Result{Crashed: true, Err: reason}
		}
		fresh, err = p.spawnFn()
		if err == nil {
			p.consecutiveFailures.Store(0)
			p.mu.Lock()
			if p.closed {
				p.mu.Unlock()
				fresh.kill()
				return Result{Crashed: true, Err: reason}
			}
			p.workers[fresh] = struct{}{}
			p.free <- fresh
			p.mu.Unlock()
			return Result{Crashed: true, Err: reason}
		}
		failures := p.consecutiveFailures.Add(1)
		if p.cfg.Logger != nil {
			p.cfg.Logger.Error("crashpool: respawn failed", slog.Any("error", err), slog.Int64("consecutiveFailures", failures))
		}
		if failures >= maxConsecutiveFailures {
			p.unavailableOnce.Do(func() { close(p.unavailable) })
			return Result{Crashed: true, Err: reason + " (circuit breaker: too many consecutive failures)"}
		}
	}
	return Result{Crashed: true, Err: reason + " (respawn failed: " + err.Error() + ")"}
}

// release returns an idle worker or terminates it when the pool is closing.
func (p *Pool) release(w *procWorker) {
	if w == nil {
		return
	}
	p.mu.Lock()
	delete(p.active, w)
	if p.closed {
		delete(p.workers, w)
		p.mu.Unlock()
		w.kill()
		return
	}
	p.free <- w
	p.mu.Unlock()
}

// Close shuts down the pool and terminates all worker subprocesses.
// Safe to call multiple times; repeated calls have no side effects.
func (p *Pool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		<-p.closeDone
		return
	}
	p.closed = true
	defer close(p.closeDone)
	close(p.done)
	workers := make([]*procWorker, 0, len(p.active)+len(p.free))
	for w := range p.active {
		workers = append(workers, w)
	}
	clear(p.active)
	for {
		select {
		case w := <-p.free:
			if w != nil {
				workers = append(workers, w)
			}
		default:
			p.mu.Unlock()
			for _, w := range workers {
				w.kill()
			}
			p.replacements.Wait()
			return
		}
	}
}
