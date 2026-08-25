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

func TestFileFactIndexFreezesFlowFacts(t *testing.T) {
	index := &FileFactIndex{}
	builder := &FlowFactBuilder{}
	builder.BeginCollection()
	builder.AddReturn(ReturnFact{Source: "value", Target: "run", Line: 4})

	index.FreezeFlowFacts(builder)
	if index.Flow == nil || len(index.Flow.Returns()) != 1 {
		t.Fatalf("FileFactIndex did not freeze flow facts: %#v", index.Flow)
	}
	builder.AddReturn(ReturnFact{Source: "later", Target: "run", Line: 5})
	if got := len(index.Flow.Returns()); got != 1 {
		t.Fatalf("frozen flow facts changed after builder mutation: %d", got)
	}
}
