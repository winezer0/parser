package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestCSharpIndexedReadIsCandidate(t *testing.T) {
	source := []byte("class C { void Sink(string x) {} string F(string[] items) { string x = items[0]; Sink(items[1]); return items[2]; } }")
	result, err := NewCSharpExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("Indexed.cs", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[basetypes.EdgeKind]bool{}
	for _, edge := range result.Edges {
		if edge.Meta[basetypes.MetaCandidate] == true {
			seen[edge.Kind] = true
		}
	}
	for _, kind := range []basetypes.EdgeKind{basetypes.EdgeValueFlow, basetypes.EdgeArgOf} {
		if !seen[kind] {
			t.Fatalf("missing candidate %s", kind)
		}
	}
}
