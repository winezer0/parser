package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"github.com/winezer0/parser/crashpool"
	"github.com/winezer0/parser/tsmgr"
)

// fileResult represents a single file parse result JSON structure
type fileResult struct {
	Path     string            `json:"path"`
	Language string            `json:"language"`
	Nodes    []json.RawMessage `json:"nodes,omitempty"`
	Edges    []json.RawMessage `json:"edges,omitempty"`
	Error    string            `json:"error,omitempty"`
	Crashed  bool              `json:"crashed"`
	Panicked bool              `json:"panicked"`
}

// outputJSON represents the overall output structure
type outputJSON struct {
	Files   []fileResult `json:"files"`
	Summary struct {
		TotalFiles int `json:"total_files"`
		Success    int `json:"success"`
		Failed     int `json:"failed"`
		TotalNodes int `json:"total_nodes"`
		TotalEdges int `json:"total_edges"`
	} `json:"summary"`
	Duration string `json:"duration"`
}

type fileEntry struct {
	relPath  string
	language string
	absPath  string
}

type cliConfig struct {
	dir     string
	workers int
	timeout time.Duration
}

func main() {
	if isWorkerMode(os.Args) {
		runWorkerMain()
		return
	}

	if err := runCLI(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func isWorkerMode(args []string) bool {
	return len(args) >= 2 && args[1] == "__parse-worker"
}

func runWorkerMain() {
	if err := crashpool.RunWorker(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "worker error: %v\n", err)
		os.Exit(1)
	}
}

func runCLI() error {
	cfg := parseCLIConfig()
	start := time.Now()

	reg := tsmgr.NewRegistry()
	reg.RegisterAll()
	defer reg.Close()

	files, err := collectFiles(cfg.dir, reg)
	if err != nil {
		return fmt.Errorf("scan directory: %w", err)
	}
	fmt.Fprintf(os.Stderr, "found %d recognized source files; starting %d workers...\n", len(files), cfg.workers)

	pool, err := newCrashPool(cfg)
	if err != nil {
		return fmt.Errorf("create crashpool: %w", err)
	}
	defer pool.Close()

	out := buildOutput(processFiles(pool, files), time.Since(start))
	return writeJSON(out)
}

func parseCLIConfig() cliConfig {
	dir := flag.String("dir", "testdata", "directory to scan")
	workers := flag.Int("workers", 0, "worker process count; 0 uses CPU count")
	timeout := flag.Duration("timeout", 45*time.Second, "per-file parse timeout")
	flag.Parse()

	workerCount := *workers
	if workerCount <= 0 {
		workerCount = runtime.NumCPU()
	}
	return cliConfig{dir: *dir, workers: workerCount, timeout: *timeout}
}

func collectFiles(dir string, reg *tsmgr.Registry) ([]fileEntry, error) {
	var files []fileEntry
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		lang, ok := reg.DetectLanguage(path)
		if !ok {
			return nil
		}
		files = append(files, fileEntry{relPath: path, language: lang, absPath: path})
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].relPath < files[j].relPath })
	return files, err
}

func newCrashPool(cfg cliConfig) (*crashpool.Pool, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return crashpool.NewPool(crashpool.Config{
		Argv:           []string{exe, "__parse-worker"},
		Workers:        cfg.workers,
		RequestTimeout: cfg.timeout,
	})
}

func processFiles(pool *crashpool.Pool, files []fileEntry) []fileResult {
	results := make([]fileResult, 0, len(files))
	for _, f := range files {
		fr := processFile(pool, f)
		results = append(results, fr)
		logFileResult(fr)
	}
	return results
}

func processFile(pool *crashpool.Pool, f fileEntry) fileResult {
	content, err := os.ReadFile(f.absPath)
	if err != nil {
		return fileResult{
			Path:     f.relPath,
			Language: f.language,
			Error:    fmt.Sprintf("read file: %v", err),
		}
	}

	res := pool.Submit(f.relPath, f.language, content, nil)
	return fileResult{
		Path:     f.relPath,
		Language: f.language,
		Nodes:    rawMessages(res.Nodes),
		Edges:    rawMessages(res.Edges),
		Error:    res.Err,
		Crashed:  res.Crashed,
		Panicked: res.Panicked,
	}
}

func rawMessages[T any](values []T) []json.RawMessage {
	if len(values) == 0 {
		return nil
	}
	out := make([]json.RawMessage, len(values))
	for i, value := range values {
		data, err := json.Marshal(value)
		if err == nil {
			out[i] = data
		}
	}
	return out
}

func logFileResult(fr fileResult) {
	fmt.Fprintf(os.Stderr, "  %s (%s): %d nodes, %d edges", fr.Path, fr.Language, len(fr.Nodes), len(fr.Edges))
	if fr.Error != "" || fr.Crashed || fr.Panicked {
		fmt.Fprintf(os.Stderr, " [FAIL: %s]", fr.Error)
	}
	fmt.Fprintln(os.Stderr)
}

func buildOutput(results []fileResult, duration time.Duration) outputJSON {
	out := outputJSON{Files: results, Duration: duration.Round(time.Millisecond).String()}
	out.Summary.TotalFiles = len(results)
	for _, result := range results {
		if result.Error != "" || result.Crashed || result.Panicked {
			out.Summary.Failed++
		} else {
			out.Summary.Success++
		}
		out.Summary.TotalNodes += len(result.Nodes)
		out.Summary.TotalEdges += len(result.Edges)
	}
	return out
}

func writeJSON(out outputJSON) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}
