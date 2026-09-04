package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyDataflow_LoopCallReturnsToLocal(t *testing.T) {
	src := []byte("def source(x):\n    return x\ndef run(items):\n    result = 0\n    for item in items:\n        if item > 0:\n            result = source(item)\n    return result\n")
	result, err := NewPythonExtractor().Extract("loop.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name == "source" && basetypes.ToNodeFromID(edge.To).Name == "result" {
			return
		}
	}
	t.Fatalf("missing loop returns_to; nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
}
