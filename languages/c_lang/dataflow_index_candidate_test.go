package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestCIndexedReadIsCandidate(t *testing.T) {
	source := []byte("int sink(int); int f(int *items) { int x = items[0]; sink(items[1]); return items[2]; }")
	result, err := NewCExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("indexed.c", source, nil)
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
