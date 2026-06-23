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

	crashpool2 "github.com/winezer0/parser/crashpool"
	"github.com/winezer0/parser/tsmgr"
)

// fileResult 单文件解析结果 JSON 结构
type fileResult struct {
	Path     string            `json:"path"`
	Language string            `json:"language"`
	Nodes    []json.RawMessage `json:"nodes,omitempty"`
	Edges    []json.RawMessage `json:"edges,omitempty"`
	Error    string            `json:"error,omitempty"`
	Crashed  bool              `json:"crashed"`
	Panicked bool              `json:"panicked"`
}

// outputJSON 整体输出结构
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

func main() {
	// __parse-worker 模式：子进程解析器
	if len(os.Args) >= 2 && os.Args[1] == "__parse-worker" {
		if err := crashpool2.RunWorker(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "worker error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 解析命令行参数
	dir := flag.String("dir", "testdata", "待扫描的目录路径（默认 testdata）")
	workers := flag.Int("workers", 0, "工作进程数（0=使用 CPU 核数）")
	timeout := flag.Duration("timeout", 45*time.Second, "单次解析超时时间")
	flag.Parse()

	if *workers <= 0 {
		*workers = runtime.NumCPU()
	}

	start := time.Now()

	// 注册所有语言提取器
	reg := tsmgr.NewRegistry()
	reg.RegisterAll()

	// 遍历目录，收集可识别语言的文件
	type fileEntry struct {
		relPath  string
		language string
		absPath  string
	}
	var files []fileEntry

	err := filepath.WalkDir(*dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		lang, ok := reg.DetectLanguage(path)
		if !ok {
			return nil
		}
		files = append(files, fileEntry{
			relPath:  path,
			language: lang,
			absPath:  path,
		})
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "扫描目录失败: %v\n", err)
		os.Exit(1)
	}

	// 按文件路径排序，保证输出稳定
	sort.Slice(files, func(i, j int) bool { return files[i].relPath < files[j].relPath })

	total := len(files)
	fmt.Fprintf(os.Stderr, "发现 %d 个可识别语言的文件，启动 %d 个工作进程...\n", total, *workers)

	// 创建 crashpool 进程池
	exe, _ := os.Executable()
	pool, err := crashpool2.NewPool(crashpool2.Config{
		Argv:           []string{exe, "__parse-worker"},
		Workers:        *workers,
		RequestTimeout: *timeout,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建进程池失败: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 提交解析任务
	results := make([]fileResult, 0, total)
	var successCount, failCount, totalNodes, totalEdges int

	for _, f := range files {
		content, err := os.ReadFile(f.absPath)
		if err != nil {
			results = append(results, fileResult{
				Path:     f.relPath,
				Language: f.language,
				Error:    fmt.Sprintf("读取文件失败: %v", err),
			})
			failCount++
			continue
		}

		res := pool.Submit(f.relPath, f.language, content)
		fr := fileResult{
			Path:     f.relPath,
			Language: f.language,
			Error:    res.Err,
			Crashed:  res.Crashed,
			Panicked: res.Panicked,
		}

		if res.Bad() {
			failCount++
		} else {
			successCount++
		}

		// 序列化 Nodes 和 Edges 为 RawMessage
		if len(res.Nodes) > 0 {
			fr.Nodes = make([]json.RawMessage, len(res.Nodes))
			for i, n := range res.Nodes {
				data, _ := json.Marshal(n)
				fr.Nodes[i] = data
			}
			totalNodes += len(res.Nodes)
		}
		if len(res.Edges) > 0 {
			fr.Edges = make([]json.RawMessage, len(res.Edges))
			for i, e := range res.Edges {
				data, _ := json.Marshal(e)
				fr.Edges[i] = data
			}
			totalEdges += len(res.Edges)
		}

		results = append(results, fr)
		fmt.Fprintf(os.Stderr, "  %s (%s): %d nodes, %d edges", f.relPath, f.language, len(res.Nodes), len(res.Edges))
		if res.Bad() {
			fmt.Fprintf(os.Stderr, " [FAIL: %s]", res.Err)
		}
		fmt.Fprintln(os.Stderr)
	}

	duration := time.Since(start)

	// 输出最终 JSON
	out := outputJSON{
		Files:    results,
		Duration: duration.Round(time.Millisecond).String(),
	}
	out.Summary.TotalFiles = total
	out.Summary.Success = successCount
	out.Summary.Failed = failCount
	out.Summary.TotalNodes = totalNodes
	out.Summary.TotalEdges = totalEdges

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(os.Stderr, "JSON 输出失败: %v\n", err)
		os.Exit(1)
	}
}
