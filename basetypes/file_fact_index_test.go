package basetypes

import "testing"

func TestBuildFileFactIndexBuildsIndex(t *testing.T) {
	function := &Node{ID: "fn", Kind: KindFunction, Name: "run"}
	result := &ExtractionResult{Nodes: []*Node{function}}

	facts := BuildFileFactIndex(result)
	if facts == nil {
		t.Fatal("FileFactIndex was not built")
	}
	if got := facts.Node("fn"); got != function {
		t.Fatalf("FileFactIndex analysis lookup = %p, want %p", got, function)
	}
}

func TestHandlerCtxStoresFileFactIndexFromFactTest(t *testing.T) {
	ctx := NewHandlerCtx()
	facts := &FileFactIndex{}

	ctx.SetFileFactIndex(facts)
	if ctx.GetFileFactIndex() != facts {
		t.Fatal("HandlerCtx did not retain the FileFactIndex")
	}
}
