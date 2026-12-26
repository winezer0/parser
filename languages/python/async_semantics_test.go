package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonAsyncSchedulingPreservesCallsWithoutGuessingTargets checks the unsupported scheduling boundary.
func TestPythonAsyncSchedulingPreservesCallsWithoutGuessingTargets(t *testing.T) {
	const source = "import asyncio\nasync def worker():\n    return 1\nasync def run():\n    task = asyncio.create_task(worker())\n    await task\n"
	result, err := NewPythonExtractor().Extract("async_flow.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	runID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			runID = node.ID
		}
	}
	if runID == "" {
		t.Fatal("missing run function")
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeSpawns {
			t.Fatalf("unproven spawn: %+v", edge)
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == runID {
			seen[basetypes.ToNodeFromID(edge.To).Name] = true
		}
	}
	if !seen["worker"] || !seen["create_task"] {
		t.Errorf("original calls missing: %v", seen)
	}
	if len(result.Quality.Diagnostics) == 0 {
		t.Fatal("missing scheduling diagnostic")
	}
	found := false
	for _, diagnostic := range result.Quality.Diagnostics {
		if diagnostic.Code == basetypes.DiagnosticAsyncExecutionUnproven && diagnostic.NodeID == runID && diagnostic.Line == 5 && diagnostic.Column == 12 {
			found = true
		}
	}
	if !found {
		t.Fatalf("incorrect scheduling diagnostic: %+v", result.Quality.Diagnostics)
	}
}
