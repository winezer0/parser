package basetypes

import "testing"

func TestFileAnalysisIndexBuildsOwnerParameterFieldAndTypeLookups(t *testing.T) {
	function := &Node{ID: "fn", Kind: KindFunction, Name: "run", StartLine: 1, EndLine: 10, Meta: map[string]any{MetaReceiver: "Worker"}}
	param := &Node{ID: "param", Kind: KindParam, Name: "input"}
	field := &Node{ID: "field", Kind: KindField, Name: "value", Meta: map[string]any{MetaReceiver: "Worker"}}
	typeNode := &Node{ID: "type", Kind: KindType, Name: "Worker"}
	result := &ExtractionResult{
		Nodes: []*Node{function, param, field, typeNode},
		Edges: []*Edge{{From: "param", To: "fn", Kind: EdgeParamOf}},
	}

	index := BuildFileAnalysisIndex(result)
	if index.Node("field") != field {
		t.Fatal("Node did not return the indexed field")
	}
	if index.Receiver("fn") != "Worker" {
		t.Fatalf("Receiver(fn) = %q, want Worker", index.Receiver("fn"))
	}
	if got := index.Params("fn", "input"); len(got) != 1 || got[0] != param {
		t.Fatalf("Params(fn, input) = %#v, want the input parameter", got)
	}
	if got := index.ParamsForOwner("fn"); len(got) != 1 || got[0] != param {
		t.Fatalf("ParamsForOwner(fn) = %#v, want the input parameter", got)
	}
	if got := index.EdgesForOwner(EdgeParamOf, "fn"); len(got) != 1 || got[0] != result.Edges[0] {
		t.Fatalf("EdgesForOwner(param_of, fn) = %#v, want the parameter edge", got)
	}
	if got := index.Fields("Worker", "value"); len(got) != 1 || got[0] != field {
		t.Fatalf("Fields(Worker, value) = %#v, want the value field", got)
	}
	if got := index.TypesNamed("Worker"); len(got) != 1 || got[0] != typeNode {
		t.Fatalf("TypesNamed(Worker) = %#v, want the Worker type", got)
	}
}

func TestFileAnalysisIndexPreservesAmbiguousCandidates(t *testing.T) {
	first := &Node{ID: "first", Kind: KindFunction, Name: "run", Meta: map[string]any{MetaReceiver: "One"}}
	second := &Node{ID: "second", Kind: KindFunction, Name: "run", Meta: map[string]any{MetaReceiver: "Two"}}
	result := &ExtractionResult{Nodes: []*Node{first, second}}
	index := BuildFileAnalysisIndex(result)

	if got := index.FunctionsNamed("run"); len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("FunctionsNamed(run) = %#v, want both candidates", got)
	}
	if got := index.Receiver("missing"); got != "" {
		t.Fatalf("Receiver(missing) = %q, want empty", got)
	}
}

// TestNodeReceiverHandlesNilNode verifies that optional metadata lookup is nil-safe.
func TestNodeReceiverHandlesNilNode(t *testing.T) {
	if got := nodeReceiver(nil); got != "" {
		t.Fatalf("nodeReceiver(nil) = %q, want empty", got)
	}
}

func TestHandlerCtxStoresFileAnalysisIndex(t *testing.T) {
	ctx := NewHandlerCtx()
	index := &FileAnalysisIndex{}
	ctx.SetFileAnalysisIndex(index)
	if got := ctx.GetFileAnalysisIndex(); got != index {
		t.Fatalf("GetFileAnalysisIndex() = %p, want %p", got, index)
	}

	var nilCtx *HandlerCtx
	nilCtx.SetFileAnalysisIndex(index)
	if got := nilCtx.GetFileAnalysisIndex(); got != nil {
		t.Fatalf("nil context returned index %p", got)
	}
}

// TestFileAnalysisIndexBuildsLineAndOffsetLookups verifies the shared source indexes.
func TestFileAnalysisIndexBuildsLineAndOffsetLookups(t *testing.T) {
	function := &Node{ID: "fn", Kind: KindFunction, Name: "run", StartLine: 2, EndLine: 4}
	call := &Edge{From: "fn", To: "callee", Kind: EdgeCalls, Line: 3}
	result := &ExtractionResult{Nodes: []*Node{function}, Edges: []*Edge{call}}
	index := BuildFileAnalysisIndexWithSource(result, []byte("a\nb\ncall()\n"))

	if got := index.FunctionsAtStartLine(2); len(got) != 1 || got[0] != function {
		t.Fatalf("FunctionsAtStartLine(2) = %#v, want run", got)
	}
	if got := index.CallsAtLine(3); len(got) != 1 || got[0] != call {
		t.Fatalf("CallsAtLine(3) = %#v, want the call edge", got)
	}
	for offset, want := range map[int]int{0: 1, 1: 1, 2: 2, 4: 3} {
		if got := index.LineAtOffset(offset); got != want {
			t.Fatalf("LineAtOffset(%d) = %d, want %d", offset, got, want)
		}
	}
}
