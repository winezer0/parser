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

func TestHandlerCtxCollectsStageDiagnostics(t *testing.T) {
	ctx := NewHandlerCtx()
	ctx.ReportStageDiagnostic(StageDiagnostic{Code: DiagnosticBindingLookupFailed, Message: "first"})
	diagnostics := ctx.TakeStageDiagnostics()
	if len(diagnostics) != 1 || diagnostics[0].Message != "first" {
		t.Fatalf("diagnostics=%#v, want first diagnostic", diagnostics)
	}
	diagnostics[0].Message = "changed"
	ctx.ReportStageDiagnostic(StageDiagnostic{Code: DiagnosticBindingLookupFailed, Message: "discarded"})
	ctx.BeginStageDiagnostics()
	if remaining := ctx.TakeStageDiagnostics(); len(remaining) != 0 {
		t.Fatalf("remaining diagnostics=%#v, want reset stage", remaining)
	}
}

func TestFileFactIndexFreezesFlowFacts(t *testing.T) {
	index := &FileFactIndex{}
	builder := &FlowFactBuilder{}
	builder.BeginCollection()
	builder.AddReturn(ReturnFact{Source: "value", Target: "run", Line: 4})

	fileBuilder := &FileFactIndexBuilder{index: index}
	fileBuilder.Freeze(builder, nil)
	if index.FlowFacts() == nil || len(index.FlowFacts().Returns()) != 1 {
		t.Fatalf("FileFactIndex did not freeze flow facts: %#v", index.FlowFacts())
	}
	builder.AddReturn(ReturnFact{Source: "later", Target: "run", Line: 5})
	if got := len(index.FlowFacts().Returns()); got != 1 {
		t.Fatalf("frozen flow facts changed after builder mutation: %d", got)
	}
}

func TestFileFactIndexBuilderIncludesLateExtractionFacts(t *testing.T) {
	result := &ExtractionResult{}
	fileBuilder := NewFileFactIndexBuilder(result, nil, nil)
	staging := fileBuilder.View()
	syntax := staging.SyntaxFacts()
	result.Nodes = []*Node{{ID: "late", Kind: KindFunction, Name: "late"}}
	result.Edges = []*Edge{{From: "late", To: "target", Kind: EdgeCalls, Line: 7}}
	builder := &FlowFactBuilder{}
	builder.BeginCollection()
	fileBuilder.Rebuild(result, nil)
	index := fileBuilder.Freeze(builder, nil)
	if index != staging || index.SyntaxFacts() != syntax {
		t.Fatal("finalization did not reuse the file staging snapshot")
	}
	if index.Node("late") == nil {
		t.Fatal("final index omitted a late node")
	}
	if got := len(index.CallsAtLine(7)); got != 1 {
		t.Fatalf("call count = %d, want 1", got)
	}
}

func TestFileFactIndexBuilderRejectsRebuildAfterFreeze(t *testing.T) {
	initial := &ExtractionResult{Nodes: []*Node{{ID: "initial", Kind: KindFunction, Name: "initial"}}}
	builder := NewFileFactIndexBuilder(initial, nil, nil)
	index := builder.Freeze(nil, nil)

	replacement := &ExtractionResult{Nodes: []*Node{{ID: "replacement", Kind: KindFunction, Name: "replacement"}}}
	builder.Rebuild(replacement, nil)
	if index.Node("initial") == nil {
		t.Fatal("frozen index was modified after Freeze")
	}
	if index.Node("replacement") != nil {
		t.Fatal("frozen index accepted a post-Freeze rebuild")
	}
}

func TestFileFactIndexQueriesReturnCopies(t *testing.T) {
	function := &Node{ID: "fn", Kind: KindFunction, Name: "run", StartLine: 1}
	call := &Edge{From: "fn", To: "target", Kind: EdgeCalls, Line: 3}
	facts := BuildFileFactIndex(&ExtractionResult{
		Nodes: []*Node{function},
		Edges: []*Edge{call},
	})

	functions := facts.Functions()
	functions[0] = nil
	named := facts.FunctionsNamed("run")
	named[0] = nil
	calls := facts.CallsAtLine(3)
	calls[0] = nil

	if facts.Functions()[0] != function {
		t.Fatal("function query exposed mutable slice storage")
	}
	if facts.FunctionsNamed("run")[0] != function {
		t.Fatal("named function query exposed mutable slice storage")
	}
	if facts.CallsAtLine(3)[0] != call {
		t.Fatal("call query exposed mutable slice storage")
	}
}
