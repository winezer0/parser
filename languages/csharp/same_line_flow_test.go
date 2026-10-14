package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpSameLineCallsKeepComplexSources checks separate call occurrences.
func TestCSharpSameLineCallsKeepComplexSources(t *testing.T) {
	const source = `class Service {
    void Sink(int value) {}
    void Run(int a, int b) { Sink(a); Sink(a + b); }
}`
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("same-line.cs", []byte(source), nil)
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
		t.Fatalf("missing parameters: %v", params)
	}
	counts := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 3 {
			counts[edge.From]++
		}
	}
	if counts[params["a"]] != 2 || counts[params["b"]] != 1 || len(counts) != 2 {
		t.Fatalf("same-line argument sources=%v, want a twice and b once", counts)
	}
}

// TestCSharpSameLineCallResultsKeepPositions checks return occurrence columns.
func TestCSharpSameLineCallResultsKeepPositions(t *testing.T) {
	const source = `class Service {
    int Produce() { return 1; }
    void Run() { int first = Produce(); int second = Produce(); }
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), fullOnly} {
		result, err := NewCSharpExtractorWithOptions(options).Extract("same-line-result.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		cols := map[int]bool{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 3 {
				cols[edge.SourceCol] = true
			}
		}
		if len(cols) != 2 || cols[0] {
			t.Fatalf("same-line C# return positions=%v, want two nonzero columns", cols)
		}
	}
}
