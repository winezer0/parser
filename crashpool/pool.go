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
	"go.uber.org/zap"
)

// defaultRequestTimeout 单次解析请求的默认超时时间
// 超时则判定工作进程卡死，会强制终止并重启，处理逻辑同进程崩溃
// 取值预留充足余量：内置解析限时为5秒，冷启动进程还需额外加载注册表耗时
const defaultRequestTimeout = 45 * time.Second

// Config 用于配置解析任务进程池
type Config struct {
	// Argv 启动子工作进程的命令行参数
	// 生产环境一般为：主程序路径 + "__parse-worker" 标识
	Argv []string
	// Env 额外环境变量，会追加到每个子进程的继承环境中
	Env []string
	// Workers 子工作进程数量，最终取值会保证至少为 1
	Workers int
	// RequestTimeout 单次解析请求的超时时长
	// 设为 0 时，使用默认超时值 defaultRequestTimeout
	RequestTimeout time.Duration
	// Logger 日志实例，用于输出进程崩溃、重启等诊断日志，允许为空
	Logger *zap.Logger
}

// Pool 管理一组固定数量的解析子工作进程，负责分发解析任务
// 支持并发调用，可在多个协程中同时执行 Submit 提交任务
type Pool struct {
	cfg    Config           // 进程池配置
	free   chan *procWorker // 空闲工作进程通道
	mu     sync.Mutex       // 互斥锁，保护关闭状态等临界操作
	closed bool             // 标记进程池是否已关闭
	seq    atomic.Uint64    // 自增请求序列号，用于匹配请求与响应

	spawns  atomic.Int64 // 工作进程创建总次数（含重启），用于监控统计
	crashes atomic.Int64 // 记录检测到的进程崩溃次数，用于监控统计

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

// NewPool 根据配置创建并启动指定数量的解析工作子进程，返回就绪的进程池实例
// 若所有工作进程均创建失败，会自动执行资源清理，不会造成资源泄漏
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

// Workers 返回已配置的工作者数量。
func (p *Pool) Workers() int { return p.cfg.Workers }

// reqTimeout 每次请求的有效截止时间。
func (p *Pool) reqTimeout() time.Duration {
	if p.cfg.RequestTimeout > 0 {
		return p.cfg.RequestTimeout
	}
	return defaultRequestTimeout
}

// Stats 获取进程池运行统计数据
// 返回值：进程累计创建次数(含初始创建、异常重启)、进程累计崩溃次数
func (p *Pool) Stats() (spawns, crashes int64) {
	return p.spawns.Load(), p.crashes.Load()
}

// spawn 启动单个解析工作子进程并返回进程实例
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

// kill 强制终止工作子进程并回收资源，避免产生僵尸进程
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

// roundTrip 发送解析请求并读取对应响应
// 管道读写出现异常，即判定子进程已异常退出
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

// Submit 提交单个文件解析任务至子工作进程执行
// 会阻塞等待空闲进程，并在指定超时时间内完成一次请求-响应交互
// 若进程崩溃或超时卡死，会强制销毁并新建进程，通过 Result.Crashed 标记异常
// 进程池始终保持配置的进程数量，调用方可持续提交任务
func (p *Pool) Submit(relPath, language string, content []byte, pc *basetypes.ParserContext) Result {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return Result{Err: "crashpool: pool is closed"}
	}

	w, ok := <-p.free
	if !ok {
		return Result{Err: "crashpool: pool is closed"}
	}

	req := extractRequest{
		Seq:      p.seq.Add(1),
		RelPath:  relPath,
		Language: language,
		Content:  content,
		Context:  pc,
	}
	var resp extractResponse
	done := make(chan error, 1)
	go func() { done <- w.roundTrip(&req, &resp) }()

	timeout := p.reqTimeout()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case err := <-done:
		if err != nil {
			return p.replace(w, "parser worker crashed: "+err.Error())
		}
		p.free <- w
		if resp.Panicked {
			return Result{Panicked: true, Err: resp.Err}
		}
		return Result{
			Nodes:       resp.Nodes,
			Edges:       resp.Edges,
			ParseErrors: resp.ParseErrors,
			HasParseErr: resp.HasParseErr,
			Err:         resp.Err,
		}
	case <-timer.C:
		// 工作进程已超时卡死，执行强制终止
		// 关闭/杀死进程后，原执行读写交互的协程会因解码失败退出，解除阻塞并将结果写入完成通道
		return p.replace(w, fmt.Sprintf("parser worker timed out after %s on %s", timeout, relPath))
	}
}

// replace 处理异常工作进程：终止已崩溃/卡死的旧进程，新建替代进程，
// 将新进程放回空闲队列并记录崩溃事件。
// 空闲通道始终维持指定进程数量，保证提交任务不会死锁；
// 若新建进程失败，则暂放回原有异常进程，等待下次使用时再次尝试重建。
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
		// 将异常进程放回通道，保证通道数量平衡
		// 该进程下次执行任务时会直接快速失败，触发新一轮重建逻辑
		p.free <- dead
		return Result{Crashed: true, Err: reason + " (respawn failed: " + err.Error() + ")"}
	}
	p.free <- fresh

	// Success - reset the failure counter.
	p.consecutiveFailures.Store(0)
	return Result{Crashed: true, Err: reason}
}

// Close 关闭整个进程池，终止所有子工作进程
// 该方法支持重复调用，多次执行不会产生副作用
func (p *Pool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	// 逐个清理空闲通道内的所有工作进程
	// 正在处理任务的进程会在任务结束后回归空闲队列，最终随程序退出由系统回收
	// 常规场景下，会在所有解析任务全部执行完毕后再调用 Close
	for i := 0; i < p.cfg.Workers; i++ {
		select {
		case w := <-p.free:
			w.kill()
		default:
		}
	}
}
