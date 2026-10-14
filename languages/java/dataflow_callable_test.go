package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaNestedMethodFlowOwnership keeps inner facts out of the outer method.
func TestJavaNestedMethodFlowOwnership(t *testing.T) {
	const source = `class Use {
 int outer(int input) { class Inner { int inner(int value) { int nested = value + 1; sink(nested); return nested; } } int own = input + 2; return own; }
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
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("nested-flow.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			inner := javaCallableTestID(t, result, basetypes.KindMethod, "inner")
			outer := javaCallableTestID(t, result, basetypes.KindMethod, "outer")
			nested := javaCallableTestID(t, result, basetypes.KindLocal, "nested")
			own := javaCallableTestID(t, result, basetypes.KindLocal, "own")
			javaAssertReturnFlow(t, result, nested, inner, outer)
			javaAssertReturnFlow(t, result, own, outer, inner)
			javaAssertArgCaller(t, result, nested, inner, outer)
			javaAssertLocalOwner(t, result, nested, inner, outer)
		})
	}
}

// TestJavaLambdaFlowOwnership assigns lambda-local facts to the closure only.
func TestJavaLambdaFlowOwnership(t *testing.T) {
	const source = `class Use {
 int outer(int input) { java.util.function.Supplier<Integer> f = () -> { int nested = input + 1; sink(nested); return nested; }; return input; }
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
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("lambda-flow.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			outer := javaCallableTestID(t, result, basetypes.KindMethod, "outer")
			nested := javaCallableTestID(t, result, basetypes.KindLocal, "nested")
			javaAssertReturnFlow(t, result, nested, closure, outer)
			javaAssertArgCaller(t, result, nested, closure, outer)
			javaAssertLocalOwner(t, result, nested, closure, outer)
			if mode.name == "full" {
				input := javaCallableTestID(t, result, basetypes.KindParam, "input")
				javaAssertFlowEdge(t, result, input, nested)
			}
		})
	}
}

// TestJavaNestedFullFlowCandidateScope keeps rejected callable work out of full flow.
func TestJavaNestedFullFlowCandidateScope(t *testing.T) {
	const source = `class Use {
 int outer(int input) { class Inner { int inner(int value) { int nested = value + 1; return nested; } } int own = input + 2; return own; }
}`
	base, err := NewJavaExtractor().Extract("candidate-flow.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	outer := javaCallableTestID(t, base, basetypes.KindMethod, "outer")
	inner := javaCallableTestID(t, base, basetypes.KindMethod, "inner")
	for _, tc := range []struct {
		name, candidate, included, excluded string
	}{
		{name: "outer_only", candidate: outer, included: "own", excluded: "nested"},
		{name: "inner_only", candidate: inner, included: "nested", excluded: "own"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := pipeline.FullValueFlowForCandidates(tc.candidate)
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewJavaExtractorWithOptions(options).Extract("candidate-flow.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if result.FullValueFlow.ExecutedCandidateCount != 1 {
				t.Fatalf("executed candidates = %d, want 1", result.FullValueFlow.ExecutedCandidateCount)
			}
			includedID := javaCallableTestID(t, result, basetypes.KindLocal, tc.included)
			includedFlow := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				if edge.To == includedID {
					includedFlow++
				}
				if basetypes.ToNodeFromID(edge.To).Name == tc.excluded {
					t.Errorf("full flow escaped candidate: %#v", edge)
				}
			}
			if includedFlow != 2 {
				t.Errorf("selected complex assignment flows = %d, want 2", includedFlow)
			}
		})
	}
}

// TestJavaClosureFullFlowCandidateAndBudget limits complex flow to one closure.
func TestJavaClosureFullFlowCandidateAndBudget(t *testing.T) {
	const source = `class Use {
 int outer(int input) { java.util.function.Supplier<Integer> f = () -> { int nested = input + 1; return nested; }; int own = input + 2; return own; }
}`
	base, err := NewJavaExtractor().Extract("closure-candidate.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closure := javaCallableTestID(t, base, basetypes.KindClosure, "")
	options := pipeline.FullValueFlowForCandidates(closure)
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	options.MaxFullValueFlowEdges = 1
	result, err := NewJavaExtractorWithOptions(options).Extract("closure-candidate.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.FullValueFlow.ExecutedCandidateCount != 1 || result.FullValueFlow.ValueFlowEdgeCount != 1 || !result.FullValueFlow.EdgeBudgetHit || result.FullValueFlow.BudgetRejectedEdgeCount == 0 {
		t.Fatalf("unexpected full-flow stats: %#v", result.FullValueFlow)
	}
	nested := javaCallableTestID(t, result, basetypes.KindLocal, "nested")
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		if edge.To != nested {
			t.Errorf("flow escaped selected closure: %#v", edge)
		}
	}
}

// TestJavaFullFlowWithoutBasePreservesSimpleSources covers selected callable roots.
func TestJavaFullFlowWithoutBasePreservesSimpleSources(t *testing.T) {
	const source = `class Use {
 int outer(int input) { class Inner { int inner(int value) { int nested = value; return nested; } } int own = input; return own; }
}`
	base, err := NewJavaExtractor().Extract("full-only-simple.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inner := javaCallableTestID(t, base, basetypes.KindMethod, "inner")
	options := pipeline.FullValueFlowForCandidates(inner)
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("full-only-simple.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	nested := javaCallableTestID(t, result, basetypes.KindLocal, "nested")
	param := javaCallableTestID(t, result, basetypes.KindParam, "value")
	localFlow, returnFlow := 0, 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		switch {
		case edge.From == param && edge.To == nested:
			localFlow++
		case edge.From == nested && edge.To == inner:
			returnFlow++
		case basetypes.ToNodeFromID(edge.To).Name == "own":
			t.Errorf("full flow escaped selected method: %#v", edge)
		}
	}
	if localFlow != 1 || returnFlow != 1 {
		t.Errorf("inner simple flows: param-to-local=%d local-to-return=%d, want 1 each", localFlow, returnFlow)
	}
}

// TestJavaSameLineClosuresHaveDistinctOwners verifies source columns separate closure identities.
func TestJavaSameLineClosuresHaveDistinctOwners(t *testing.T) {
	const source = `class Use {
 int outer(int input) { java.util.function.Supplier<Integer> first = () -> { int a = input + 1; return a; }; java.util.function.Supplier<Integer> second = () -> { int b = input + 2; return b; }; return input; }
}`
	result, err := NewJavaExtractor().Extract("same-line-closures.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var closures []string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closures = append(closures, node.ID)
		}
	}
	if len(closures) != 2 || closures[0] == closures[1] {
		t.Fatalf("same-line closure IDs = %#v, want two distinct IDs", closures)
	}
	a := javaCallableTestID(t, result, basetypes.KindLocal, "a")
	b := javaCallableTestID(t, result, basetypes.KindLocal, "b")
	javaAssertLocalOwner(t, result, a, closures[0], closures[1])
	javaAssertLocalOwner(t, result, b, closures[1], closures[0])
	javaAssertReturnFlow(t, result, a, closures[0], closures[1])
	javaAssertReturnFlow(t, result, b, closures[1], closures[0])
}

// TestJavaNestedCallableReturnsToOwnership keeps direct call returns on their callable.
func TestJavaNestedCallableReturnsToOwnership(t *testing.T) {
	const source = `class Use {
 int outer(int input) { class Inner { int inner(int value) { return supply(value); } } java.util.function.Supplier<Integer> f = () -> { return supply(input); }; return supply(input); }
 int supply(int x) { return x; }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("nested-returns.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			inner := javaCallableTestID(t, result, basetypes.KindMethod, "inner")
			outer := javaCallableTestID(t, result, basetypes.KindMethod, "outer")
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			counts := map[string]int{inner: 0, closure: 0, outer: 0}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReturnsTo {
					if _, ok := counts[edge.To]; ok {
						counts[edge.To]++
					}
				}
			}
			for owner, count := range counts {
				if count != 1 {
					t.Errorf("returns_to for %q = %d, want 1", owner, count)
				}
			}
		})
	}
}

// javaCallableTestID finds one exact callable or local test node.
func javaCallableTestID(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) string {
	t.Helper()
	var id string
	for _, node := range result.Nodes {
		if node.Kind == kind && (name == "" || node.Name == name) {
			if id != "" {
				t.Fatalf("multiple %s nodes named %q", kind, name)
			}
			id = node.ID
		}
	}
	if id == "" {
		t.Fatalf("missing %s node named %q", kind, name)
	}
	return id
}

// javaAssertReturnFlow verifies the source returns only to its own callable.
func javaAssertReturnFlow(t *testing.T, result *basetypes.ExtractionResult, source, owner, wrongOwner string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow || edge.From != source {
			continue
		}
		if edge.To == wrongOwner {
			t.Errorf("return flow leaked to another callable: %#v", edge)
		}
		if edge.To == owner {
			count++
		}
	}
	if count != 1 {
		t.Errorf("return flows from %q to %q = %d, want 1", source, owner, count)
	}
}

// javaAssertArgCaller verifies that an argument fact has only one callable owner.
func javaAssertArgCaller(t *testing.T, result *basetypes.ExtractionResult, source, owner, wrongOwner string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.From != source {
			continue
		}
		caller, _ := edge.Meta[basetypes.MetaCallerCallable].(string)
		if caller == wrongOwner {
			t.Errorf("argument fact leaked to another callable: %#v", edge)
		}
		if caller == owner {
			count++
		}
	}
	if count != 1 {
		t.Errorf("argument facts from %q owned by %q = %d, want 1", source, owner, count)
	}
}

// javaAssertLocalOwner verifies that a local belongs to one lexical callable.
func javaAssertLocalOwner(t *testing.T, result *basetypes.ExtractionResult, local, owner, wrongOwner string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeMemberOf || edge.From != local {
			continue
		}
		if edge.To == wrongOwner {
			t.Errorf("local leaked to another callable: %#v", edge)
		}
		if edge.To == owner {
			count++
		}
	}
	if count != 1 {
		t.Errorf("local membership to %q = %d, want 1", owner, count)
	}
}

// javaAssertFlowEdge requires one exact value-flow edge between two nodes.
func javaAssertFlowEdge(t *testing.T, result *basetypes.ExtractionResult, from, to string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == from && edge.To == to {
			count++
		}
	}
	if count != 1 {
		t.Errorf("value_flow %q -> %q = %d, want 1", from, to, count)
	}
}
