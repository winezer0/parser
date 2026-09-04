package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestRsDataflow_LoopCallReturnsToLocal(t *testing.T) {
	src := []byte("fn source(x: i32) -> i32 { x }\nfn run(items: &[i32]) -> i32 { let mut result = 0; for item in items { if *item > 0 { result = source(*item); } } result }\n")
	result, err := NewRustExtractor().Extract("loop.rs", src, nil)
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
