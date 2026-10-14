package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaLambdaParametersAndCapture verifies lexical parameter and local endpoints.
func TestJavaLambdaParametersAndCapture(t *testing.T) {
	const source = `class Use {
 int outer(int input) {
  int captured = input;
  java.util.function.Function<Integer,Integer> f = (int value) -> { int own = value; sink(captured); return own; };
  return input;
 }
 void sink(int x) {}
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("lambda-semantics.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			outer := javaCallableTestID(t, result, basetypes.KindMethod, "outer")
			value := javaCallableTestID(t, result, basetypes.KindParam, "value")
			own := javaCallableTestID(t, result, basetypes.KindLocal, "own")
			captured := javaCallableTestID(t, result, basetypes.KindLocal, "captured")
			javaAssertFlowEdge(t, result, value, own)
			javaAssertReturnFlow(t, result, own, closure, outer)
			javaAssertArgCaller(t, result, captured, closure, outer)
			javaAssertLocalOwner(t, result, captured, outer, closure)
			javaAssertEdge(t, result, basetypes.EdgeParamOf, value, closure)
			javaAssertEdge(t, result, basetypes.EdgeCaptures, closure, captured)
			javaAssertCallOwner(t, result, "sink", closure, outer)
		})
	}
}

// TestJavaExpressionLambdaReturn verifies inferred parameters and expression returns.
func TestJavaExpressionLambdaReturn(t *testing.T) {
	const source = `class Use {
 int outer(int input) { java.util.function.Function<Integer,Integer> f = x -> x; return input; }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full_only", options: func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("lambda-expression.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			outer := javaCallableTestID(t, result, basetypes.KindMethod, "outer")
			x := javaCallableTestID(t, result, basetypes.KindParam, "x")
			javaAssertEdge(t, result, basetypes.EdgeParamOf, x, closure)
			javaAssertReturnFlow(t, result, x, closure, outer)
		})
	}
}

// TestJavaNestedLambdaCaptureWithFullCandidate keeps an inner capture on its parent closure.
func TestJavaNestedLambdaCaptureWithFullCandidate(t *testing.T) {
	const source = `class Use {
 Object outer(int input) {
  java.util.function.Function<Integer,java.util.function.Supplier<Integer>> f = x -> { int local = x; return () -> local; };
  return f;
 }
}`
	base, err := NewJavaExtractor().Extract("nested-lambda-capture.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	outer := javaCallableTestID(t, base, basetypes.KindMethod, "outer")
	outerClosure, innerClosure := "", ""
	for _, edge := range base.Edges {
		if edge.Kind != basetypes.EdgeMemberOf {
			continue
		}
		if edge.To == outer && basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindClosure {
			outerClosure = edge.From
		}
	}
	for _, edge := range base.Edges {
		if edge.Kind == basetypes.EdgeMemberOf && edge.To == outerClosure && basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindClosure {
			innerClosure = edge.From
		}
	}
	if outerClosure == "" || innerClosure == "" || outerClosure == innerClosure {
		t.Fatalf("nested closure owners: outer=%q inner=%q", outerClosure, innerClosure)
	}
	options := pipeline.FullValueFlowForCandidates(innerClosure)
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("nested-lambda-capture.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	local := javaCallableTestID(t, result, basetypes.KindLocal, "local")
	javaAssertLocalOwner(t, result, local, outerClosure, innerClosure)
	javaAssertEdge(t, result, basetypes.EdgeCaptures, innerClosure, local)
	javaAssertReturnFlow(t, result, local, innerClosure, outerClosure)
	if result.FullValueFlow.ExecutedCandidateCount != 1 {
		t.Errorf("executed candidates = %d, want 1", result.FullValueFlow.ExecutedCandidateCount)
	}
}

// TestJavaExpressionLambdaCallReturn keeps call, argument, and return ownership aligned.
func TestJavaExpressionLambdaCallReturn(t *testing.T) {
	const source = `class Use {
 int outer(int input) { java.util.function.Function<Integer,Integer> f = x -> supply(x); return input; }
 int supply(int y) { return y; }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full_only", options: func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("lambda-call-return.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			outer := javaCallableTestID(t, result, basetypes.KindMethod, "outer")
			x := javaCallableTestID(t, result, basetypes.KindParam, "x")
			javaAssertArgCaller(t, result, x, closure, outer)
			javaAssertCallOwner(t, result, "supply", closure, outer)
			count := 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReturnsTo && edge.To == closure {
					count++
				}
			}
			if count != 1 {
				t.Errorf("closure returns_to = %d, want 1", count)
			}
		})
	}
}

// TestJavaLambdaCaptureParameterAndDisabledClosureStage checks P0 callable identity.
func TestJavaLambdaCaptureParameterAndDisabledClosureStage(t *testing.T) {
	const source = `class Use {
 int outer(int input) { java.util.function.Supplier<Integer> f = () -> input; return input; }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default", options: pipeline.DefaultExtractOptions()},
		{name: "no_closure_stage", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageClosures: true}}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("lambda-param-capture.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			input := javaCallableTestID(t, result, basetypes.KindParam, "input")
			javaAssertFlowEdge(t, result, input, closure)
			if mode.name == "default" {
				javaAssertEdge(t, result, basetypes.EdgeCaptures, closure, input)
			}
		})
	}
}

// javaAssertEdge verifies one exact relation between two graph nodes.
func javaAssertEdge(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.EdgeKind, from, to string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind == kind && edge.From == from && edge.To == to {
			count++
		}
	}
	if count != 1 {
		t.Errorf("%s %q -> %q = %d, want 1", kind, from, to, count)
	}
}

// javaAssertCallOwner checks that one named call belongs to the closure only.
func javaAssertCallOwner(t *testing.T, result *basetypes.ExtractionResult, callee, owner, wrongOwner string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != callee {
			continue
		}
		if edge.From == wrongOwner {
			t.Errorf("call leaked to outer method: %#v", edge)
		}
		if edge.From == owner {
			count++
		}
	}
	if count != 1 {
		t.Errorf("%q calls owned by closure = %d, want 1", callee, count)
	}
}
