package crashpool

import (
	"encoding/gob"
	"fmt"
	"io"
	"runtime/debug"

	"github.com/winezer0/parser/tsmgr"
)

// 该部分是 crashpool 崩溃隔离进程池 里子解析工作进程的核心实现，
// 和前面主进程 Pool、文件隔离 Quarantine 配套协作，专门运行在独立子进程中，
// 接收主进程下发的代码解析任务、执行语法提取、捕获运行恐慌并回传结果，实现解析故障与主索引流程隔离。

// RunWorker 子进程入口函数
// 从输入流 r 解析解析任务请求，执行解析后通过输出流 w 回传 gob 格式响应
// 当读取到流结束符(EOF)时正常退出并返回 nil
// 调用方式：由主进程隐式调用 gortex __parse-worker 子命令拉起该子进程
// 进程生命周期由上层主进程 Pool 统一管理：子进程持续运行，直到标准输入被关闭或被强制杀死
func RunWorker(r io.Reader, w io.Writer) error {
	reg := tsmgr.NewRegistry()
	reg.RegisterAll()
	registerWorkerGrammars(reg)
	registerWorkerExtractorPlugins(reg)
	registerWorkerFallbackChunkers(reg)
	return serveWorker(reg, r, w)
}

// serveWorker 解析任务主循环
// 单独抽离该逻辑，脱离入口函数，方便单元测试使用内存版注册表调试
// 逻辑：循环读取请求 → 执行解析 → 编码返回结果
func serveWorker(reg *tsmgr.Registry, r io.Reader, w io.Writer) error {
	dec := gob.NewDecoder(r)
	enc := gob.NewEncoder(w)
	for {
		var req extractRequest
		if err := dec.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		resp := serveOne(reg, req)
		if err := enc.Encode(&resp); err != nil {
			return err
		}
	}
}

// serveOne 执行单次文件解析，并内置 panic 捕获机制
// 说明：
//  1. 解析器内部触发 Go 代码恐慌（逻辑bug、深度递归、数组越界等）：会被捕获，转为错误响应返回，子进程可继续运行
//  2. 底层 C 语法库崩溃（段错误 SIGSEGV、内存溢出 OOM）：属于不可恢复故障，会直接导致子进程退出
//     主进程通过管道断开感知进程异常，进而将问题文件加入隔离名单、重启新工作进程
func serveOne(reg *tsmgr.Registry, req extractRequest) (resp extractResponse) {
	resp.Seq = req.Seq
	defer func() {
		if rec := recover(); rec != nil {
			resp.Nodes = nil
			resp.Edges = nil
			resp.Err = fmt.Sprintf("extractor panic: %v\n%s", rec, debug.Stack())
			resp.Panicked = true
		}
	}()

	ext, ok := reg.GetByLanguage(req.Language)
	if !ok || ext == nil {
		resp.Err = "crashpool: no extractor for language " + req.Language
		return resp
	}
	result, err := ext.Extract(req.RelPath, req.Content)
	if err != nil {
		resp.Err = err.Error()
		return resp
	}
	if result != nil {
		resp.Nodes = result.Nodes
		resp.Edges = result.Edges
		if result.Tree != nil {
			if result.Tree.HasParseErrors() {
				resp.HasParseErr = true
				resp.ParseErrors = result.Tree.CountParseErrors()
			}
			result.Tree.Release()
		}
	}
	return resp
}
