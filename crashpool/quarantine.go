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

// This file implements the file isolation / fault blacklist persistence module
// for the crashpool package, working with the crashpool subprocess parsing worker pool.
// Its core purpose is to manage problematic files that cause parsing failures, preventing
// repeated triggering of parser crashes, hangs, or panics, ensuring stable indexing service.

// isRetryableRenameError determines whether a file rename failure is a temporary
// retryable error. On Windows, files often fail temporarily due to locking/sharing
// violations, so retries are allowed by default. On Unix-like systems, only permission
// errors are retried.
func isRetryableRenameError(err error) bool {
	if err == nil {
		return false
	}
	// On Windows, file locks and sharing violations often cause temporary rename failures.
	// By default, retry these operations.
	if runtime.GOOS == "windows" {
		return true
	}
	// On Unix systems, only retry obvious permission errors.
	return os.IsPermission(err)
}

// QuarantineEntry records the isolation state of a single file that failed parsing.
type QuarantineEntry struct {
	RelPath string `json:"rel_path"`
	Reason  string `json:"reason"`
	// MtimeNano: last modification time of the file (nanoseconds).
	// Used to determine if the file has changed: if modified, quarantine is lifted and a retry is allowed.
	MtimeNano int64  `json:"mtime_nano"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
	Attempts  int    `json:"attempts"`
}

// Quarantine is a persistent isolation pool for files that caused parsing failures
// (backed by a JSON file). Purpose: the blacklist survives process restarts, avoiding
// repeated parsing of problematic files. The zero value is not directly usable; it must
// be initialized via LoadQuarantine. Supports nil-safe calls: all methods on a nil
// instance are no-ops (equivalent to isolation being disabled).
type Quarantine struct {
	mu      sync.Mutex
	path    string
	entries map[string]*QuarantineEntry
}

// LoadQuarantine reads the local quarantine record file and initializes the manager.
// Features:
//  1. If the file does not exist, is corrupted, or fails to parse, it is treated as an
//     empty quarantine list without returning an error.
//  2. Passing an empty path enables memory-only mode; Save performs no disk I/O.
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

// IsQuarantined determines whether a file should be skipped during parsing.
// Rules:
//  1. File is in the quarantine list AND its current mtime matches the recorded mtime
//     (file unchanged) → quarantined, skip parsing.
//  2. File has been modified (mtime differs) → automatically un-quarantined, one retry allowed.
//  3. q is nil → isolation disabled, returns false directly.
func (q *Quarantine) IsQuarantined(relPath string, mtimeNano int64) bool {
	if q == nil {
		return false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	e, ok := q.entries[relPath]
	return ok && e.MtimeNano == mtimeNano
}

// Add puts a file into the quarantine list (called when parsing fails).
// If the file already exists in the list, updates the reason, file mtime, last-seen
// timestamp, and increments the attempt counter.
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

// Forget removes a file from the quarantine list.
// Scenario: the file was modified and re-parsed successfully, so isolation is lifted.
func (q *Quarantine) Forget(relPath string) {
	if q == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.entries, relPath)
}

// Entries returns a snapshot of quarantined files sorted by file path in ascending order.
// Used for viewing, exporting, logging, and admin UI display.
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

// Len returns the number of currently quarantined files.
func (q *Quarantine) Len() int {
	if q == nil {
		return 0
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.entries)
}

// Save persists the in-memory quarantine records to a JSON file.
// Core optimizations:
//  1. Write to a temporary file first, then atomically rename, avoiding concurrent
//     write corruption and file damage.
//  2. Auto-retry on Windows file-locking/permission temporary errors (up to 10 times).
//  3. Random jitter backoff to prevent thundering-herd retries.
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
	// Unique temporary name for concurrent saves.
	// The indexer re-indexes files in parallel through a shared quarantine area;
	// writes do not overwrite each other before the rename completes.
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
	// On Windows, renames may fail with temporary permission errors due to file locking.
	// Retry a few times with random intervals between attempts.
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
		// Add random jitter to avoid thundering-herd retries.
		jitter := time.Duration(5+rand.Intn(20)) * time.Millisecond
		time.Sleep(jitter)
	}
	_ = os.Remove(tmp)
	return lastErr
}
