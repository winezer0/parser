package crashpool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	"math/rand"
)

// 此文件属于 crashpool 包下的文件隔离 / 故障黑名单持久化模块，配合 crashpool 子进程解析工作池共同使用，
// 核心用于管控解析异常的问题文件，防止重复触发解析器崩溃、卡死、程序 panic，保障代码索引服务稳定运行。

// isRetryableRenameError 判断文件重命名失败是否为**临时可重试错误**
// Windows 下文件常因占用/锁定导致临时失败，默认允许重试
// 类 Unix 系统仅权限错误允许重试
func isRetryableRenameError(err error) bool {
	if err == nil {
		return false
	}
	//在 Windows 上，文件锁定和共享违规通常会导致临时重命名失败。默认情况下，请重试这些操作。
	if runtime.GOOS == "windows" {
		return true
	}
	//在 Unix Unix 系统上，仅重试明显的权限错误。
	return os.IsPermission(err)
}

// QuarantineEntry 单个解析失败文件的隔离记录
type QuarantineEntry struct {
	RelPath string `json:"rel_path"`
	Reason  string `json:"reason"`
	// MtimeNano：文件最后修改时间(纳秒级)
	// 用于判断文件是否被修改：文件变了则解除隔离，允许重试
	MtimeNano int64  `json:"mtime_nano"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
	Attempts  int    `json:"attempts"`
}

// Quarantine 解析异常文件持久化隔离池（JSON 文件存储）
// 作用：进程重启后依然保留黑名单，避免重复解析问题文件
// 零值不可直接使用，必须通过 LoadQuarantine 初始化
// 支持 nil 安全调用：nil 实例所有方法均为空操作（相当于不启用隔离）
type Quarantine struct {
	mu      sync.Mutex
	path    string
	entries map[string]*QuarantineEntry
}

// LoadQuarantine 读取本地隔离记录文件，初始化隔离管理器
// 特性：
// 1. 文件不存在/格式损坏/解析失败，均视为空隔离列表，不报错
// 2. 传入空路径：仅内存模式，Save 无实际落盘操作
func LoadQuarantine(path string) *Quarantine {
	q := &Quarantine{path: path, entries: map[string]*QuarantineEntry{}}
	if path == "" {
		return q
	}
	data, err := os.ReadFile(path) //nolint:gosec // path is daemon-internal
	if err != nil {
		return q
	}
	var list []*QuarantineEntry
	if json.Unmarshal(data, &list) != nil {
		return q
	}
	for _, e := range list {
		if e != nil && e.RelPath != "" {
			q.entries[e.RelPath] = e
		}
	}
	return q
}

// IsQuarantined 判断指定文件是否需要跳过解析
// 规则：
// 1. 文件在隔离列表中 + 当前文件修改时间 == 记录中的时间（文件未变更）→ 隔离，跳过解析
// 2. 文件被修改（mtime 不一致）→ 自动解除隔离，允许重试一次
// 3. q 为 nil → 不启用隔离，直接返回 false
func (q *Quarantine) IsQuarantined(relPath string, mtimeNano int64) bool {
	if q == nil {
		return false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	e, ok := q.entries[relPath]
	return ok && e.MtimeNano == mtimeNano
}

// Add 将文件加入隔离列表（解析失败时调用）
// 重复添加：更新失败原因、文件时间、最后异常时间、累加失败次数
func (q *Quarantine) Add(relPath, reason string, mtimeNano int64) {
	if q == nil || relPath == "" {
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	q.mu.Lock()
	defer q.mu.Unlock()
	if e, ok := q.entries[relPath]; ok {
		e.Reason = reason
		e.MtimeNano = mtimeNano
		e.LastSeen = now
		e.Attempts++
		return
	}
	q.entries[relPath] = &QuarantineEntry{
		RelPath:   relPath,
		Reason:    reason,
		MtimeNano: mtimeNano,
		FirstSeen: now,
		LastSeen:  now,
		Attempts:  1,
	}
}

// Forget 从隔离列表中删除指定文件
// 场景：文件修改后重试解析成功，解除隔离
func (q *Quarantine) Forget(relPath string) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.entries, relPath)
}

// Entries 返回**按文件路径升序排序**的隔离文件快照
// 用于查看、导出、日志、管理界面展示
func (q *Quarantine) Entries() []QuarantineEntry {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]QuarantineEntry, 0, len(q.entries))
	for _, e := range q.entries {
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RelPath < out[j].RelPath })
	return out
}

// Len 返回当前被隔离的文件数量
func (q *Quarantine) Len() int {
	if q == nil {
		return 0
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.entries)
}

// Save 将内存中的隔离记录持久化到 JSON 文件
// 核心优化：
// 1. 先写临时文件，再原子重命名，避免并发写入覆盖、文件损坏
// 2. Windows 文件锁定/权限临时错误自动重试（最多10次）
// 3. 随机抖动退避，防止并发重试造成惊群效应
func (q *Quarantine) Save() error {
	if q == nil || q.path == "" {
		return nil
	}
	entries := q.Entries()
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(q.path), 0o755); err != nil {
		return err
	}
	// 唯一的临时名称，用于并发保存
	// 索引器通过一个共享的隔离区并行重新索引文件，在重命名前不会互相覆盖彼此正在进行的写入操作。
	f, err := os.CreateTemp(filepath.Dir(q.path), ".quarantine-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	// 在 Windows 上，由于文件锁定，重命名可能会因临时权限错误而失败。
	// 请尝试几次，并随机间隔时间重试。
	const maxRetries = 10
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		lastErr = os.Rename(tmp, q.path)
		if lastErr == nil {
			return nil
		}
		if !isRetryableRenameError(lastErr) {
			_ = os.Remove(tmp)
			return lastErr
		}
		// 添加随机抖动，避免重试时出现密集请求
		jitter := time.Duration(5+rand.Intn(20)) * time.Millisecond
		time.Sleep(jitter)
	}
	_ = os.Remove(tmp)
	return lastErr
}
