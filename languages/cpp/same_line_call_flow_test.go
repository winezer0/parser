package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppSameLineCallsKeepComplexArgumentSources checks call-site value flow.
func TestCppSameLineCallsKeepComplexArgumentSources(t *testing.T) {
	const source = `void sink(int value) {}
void run(int a, int b) { sink(a); sink(a + b); }
`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("same-line.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && (node.Name == "a" || node.Name == "b") {
			params[node.Name] = node.ID
		}
	}
	if params["a"] == "" || params["b"] == "" {
		t.Fatalf("missing parameter nodes: %v", params)
	}
	counts := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 {
			counts[edge.From]++
		}
	}
	if counts[params["a"]] != 2 || counts[params["b"]] != 1 || len(counts) != 2 {
		t.Fatalf("same-line argument sources=%v, want a twice and b once", counts)
	}
}
