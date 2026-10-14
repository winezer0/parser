package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonAsyncSpawnsKeepCallableOwner checks async call and await ownership.
func TestPythonAsyncSpawnsKeepCallableOwner(t *testing.T) {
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
	seen := map[int]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeSpawns {
			continue
		}
		if edge.From != runID {
			t.Errorf("spawn owner=%s", edge.From)
		}
		seen[edge.Line] = basetypes.ToNodeFromID(edge.To).Name
	}
	if len(seen) != 1 || seen[5] != "worker" {
		t.Errorf("spawn targets=%v", seen)
	}
}
