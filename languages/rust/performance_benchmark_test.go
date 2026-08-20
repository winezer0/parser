package rust

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// BenchmarkRustUnresolvedCallArgCount measures repeated unresolved call target lookup.
func BenchmarkRustUnresolvedCallArgCount(b *testing.B) {
	source := []byte(`fn helper(a: i32, b: i32) -> i32 {
    a + b
}
fn run() {
` + strings.Repeat(`    helper(1, 2);
`, 128) + `}
`)
	extractor := NewRustExtractor()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := extractor.Extract("calls.rs", source, nil)
		if err != nil {
			b.Fatal(err)
		}
		if result == nil || len(result.Nodes) == 0 {
			b.Fatal("extraction returned no nodes")
		}
	}
}

// TestRustUnresolvedCallCarriesKnownArgCount verifies the unresolved call target metadata.
func TestRustUnresolvedCallCarriesKnownArgCount(t *testing.T) {
	source := []byte(`fn helper(a: i32, b: i32) -> i32 {
    a + b
}
fn run() {
    helper(1, 2);
}
`)
	result, err := NewRustExtractor().Extract("calls.rs", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var runID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindFunction && node.Name == "run" {
			runID = node.ID
			break
		}
	}
	if runID == "" {
		t.Fatal("expected run function node")
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != runID {
			continue
		}
		if edge.ArgCount != nil && edge.ArgCount.Contains(2) {
			return
		}
	}
	t.Fatal("expected unresolved helper call with arg count 2")
}
