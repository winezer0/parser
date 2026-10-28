package crashpool

import (
	"encoding/gob"
	"fmt"
	"io"
	"runtime/debug"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsmgr"
)

// This file contains the core implementation of the child parsing worker process
// in the crashpool isolated process pool, working with the main process Pool and
// file quarantine. It runs in an independent subprocess, receives code parsing tasks
// dispatched by the main process, executes syntax extraction, captures runtime panics,
// and returns results, thus isolating parsing failures from the main indexing flow.

// RunWorker is the subprocess entry function.
// It reads parsing task requests from input stream r, executes parsing,
// then writes gob-encoded responses back through output stream w.
// It exits normally and returns nil when EOF is read from the input stream.
// Invocation: the main process implicitly invokes the gortex __parse-worker
// subprocess command to launch this worker.
// Process lifecycle is managed by the upper Pool: the subprocess runs continuously
// until its standard input is closed or it is forcibly killed.
func RunWorker(r io.Reader, w io.Writer) error {
	reg := tsmgr.NewRegistry()
	reg.RegisterAll()
	defer reg.Close()
	return serveWorker(reg, r, w)
}

// serveWorker is the main loop for parsing tasks.
// Extracted as a separate function from the entry point to facilitate
// unit testing with an in-memory registry for debugging.
// Logic: read request → execute parsing → encode and return result.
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

// serveOne executes a single file parse with built-in panic recovery.
// Notes:
//  1. Go-level panics within the extractor (logic bugs, deep recursion, out-of-bounds, etc.)
//     are caught and returned as error responses; the subprocess continues running.
//  2. Crashes in the underlying C grammar library (SIGSEGV segfault, OOM, etc.) are
//     unrecoverable and cause the subprocess to exit immediately.
//     The main process detects the failure via pipe disconnection, adds the problematic
//     file to the quarantine list, and restarts a new worker process.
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
	configured := pipeline.ApplyExtractOptions(ext, req.Options)
	result, err := configured.Extract(req.RelPath, req.Content, req.Context)
	if result != nil {
		resp.Nodes = result.Nodes
		resp.Edges = result.Edges
		resp.PendingDataflowFacts = result.PendingDataflowFacts
		resp.ConstValues = result.ConstValues
		resp.ImportBindingFacts = result.ImportBindingFacts
		resp.Timing = result.Timing
		resp.FullValueFlow = result.FullValueFlow
		resp.Quality = result.Quality
		resp.ParseErrors = result.Quality.DiagnosticCount(basetypes.DiagnosticParseError)
		resp.HasParseErr = resp.ParseErrors > 0
		if result.Tree != nil {
			result.Tree.Release()
		}
	}
	if err != nil {
		resp.Err = err.Error()
		return resp
	}
	return resp
}
