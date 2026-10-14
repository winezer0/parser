package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustReturnAfterInnerShadowUsesOuterLocal checks lexical value-flow bindings.
func TestRustReturnAfterInnerShadowUsesOuterLocal(t *testing.T) {
	src := []byte(`fn run(outer: i32, inner: i32) -> i32 {
    let value = outer;
    { let value = inner; }
    return value;
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("Shadow.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, outerLocal, innerLocal := "", "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindLocal && node.Name == "value" {
					if node.StartLine == 2 {
						outerLocal = node.ID
					}
					if node.StartLine == 3 {
						innerLocal = node.ID
					}
				}
			}
			if owner == "" || outerLocal == "" || innerLocal == "" || outerLocal == innerLocal {
				t.Fatalf("owner=%q outer=%q inner=%q", owner, outerLocal, innerLocal)
			}
			seen := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.To != owner || edge.Line != 4 {
					continue
				}
				seen = true
				if edge.From != outerLocal {
					t.Errorf("return source=%q, want outer local %q", edge.From, outerLocal)
				}
			}
			if !seen {
				t.Fatal("missing return value flow")
			}
		})
	}
}

// TestRustCallAfterInnerShadowUsesOuterLocal checks argument sources across blocks.
func TestRustCallAfterInnerShadowUsesOuterLocal(t *testing.T) {
	src := []byte(`fn sink(_: i32) {}
fn run(outer: i32, inner: i32) {
    let value = outer;
    { let value = inner; sink(value); }
    sink(value);
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("Shadow.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			locals := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal && node.Name == "value" {
					locals[node.StartLine] = node.ID
				}
			}
			if locals[3] == "" || locals[4] == "" || locals[3] == locals[4] {
				t.Fatalf("locals=%v", locals)
			}
			for line, want := range map[int]string{4: locals[4], 5: locals[3]} {
				found := false
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeArgOf || edge.Line != line {
						continue
					}
					found = true
					if edge.From != want {
						t.Errorf("line %d argument source=%q, want %q", line, edge.From, want)
					}
				}
				if !found {
					t.Errorf("missing argument at line %d", line)
				}
			}
		})
	}
}

// TestRustNestedFunctionDoesNotLeakIntoOuterFlow checks callable ownership.
func TestRustNestedFunctionDoesNotLeakIntoOuterFlow(t *testing.T) {
	src := []byte(`fn outer(value: i32) -> i32 {
    fn inner(value: i32) -> i32 { return value; }
    return value;
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("Nested.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, inner := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindFunction && node.Name == "inner" {
					inner = node.ID
				}
			}
			if owner == "" || inner == "" {
				t.Fatalf("outer=%q inner=%q", owner, inner)
			}
			seenInner := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner && edge.Line == 2 {
					t.Errorf("inner return attributed to outer: %+v", edge)
				}
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == inner && edge.Line == 2 {
					seenInner = true
				}
			}
			if !seenInner {
				t.Error("missing inner function return flow")
			}
		})
	}
}

// TestRustClosureReturnDoesNotBelongToOuter checks closure boundary ownership.
func TestRustClosureReturnDoesNotBelongToOuter(t *testing.T) {
	src := []byte(`fn outer(value: i32) -> i32 {
    let callback = || { return value + 1; };
    return value;
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("Closure.rs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			owner := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "outer" {
					owner = node.ID
				}
			}
			if owner == "" {
				t.Fatal("missing outer function")
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner && edge.Line == 2 {
					t.Errorf("closure return attributed to outer: %+v", edge)
				}
			}
		})
	}
}
