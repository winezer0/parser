package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustImplicitReturnUsesTailExpression checks Rust expression-bodied returns.
func TestRustImplicitReturnUsesTailExpression(t *testing.T) {
	const source = `fn run(value: i32) -> i32 { value }`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("tail.rs", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, param := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "run" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindParam && node.Name == "value" {
					param = node.ID
				}
			}
			if owner == "" || param == "" {
				t.Fatalf("owner=%q param=%q", owner, param)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.From == param && edge.To == owner {
					return
				}
			}
			t.Fatal("missing implicit return flow")
		})
	}
}

// TestRustSemicolonStatementDoesNotProduceImplicitReturn checks unit body semantics.
func TestRustSemicolonStatementDoesNotProduceImplicitReturn(t *testing.T) {
	const source = `fn run(value: i32) { value; }`
	result, err := NewRustExtractor().Extract("semicolon.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			owner = node.ID
		}
	}
	if owner == "" {
		t.Fatal("missing run function")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
			t.Errorf("semicolon expression created return flow: %+v", edge)
		}
	}
}

// TestRustImplicitBranchReturnKeepsAlternatives checks tail control flow.
func TestRustImplicitBranchReturnKeepsAlternatives(t *testing.T) {
	const source = `fn run(flag: bool, left: i32, right: i32) -> i32 { if flag { left } else { right } }`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("branch_tail.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, params := "", map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam {
			params[node.Name] = node.ID
		}
	}
	if owner == "" || params["left"] == "" || params["right"] == "" {
		t.Fatalf("owner=%q params=%v", owner, params)
	}
	seen := map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
			seen[edge.From] = true
		}
	}
	if !seen[params["left"]] || !seen[params["right"]] || seen[params["flag"]] {
		t.Errorf("branch return sources=%v", seen)
	}
}

// TestRustTailBlockUsesItsOwnShadowedLocal checks block result scope.
func TestRustTailBlockUsesItsOwnShadowedLocal(t *testing.T) {
	const source = `fn run(outer: i32, inner: i32) -> i32 {
    let value = outer;
    { let value = inner; value }
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("tail_block.rs", []byte(source), nil)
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
	if owner == "" || innerLocal == "" || outerLocal == "" {
		t.Fatalf("owner=%q outer=%q inner=%q", owner, outerLocal, innerLocal)
	}
	seen := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow || edge.To != owner {
			continue
		}
		if edge.From == innerLocal {
			seen = true
		} else {
			t.Errorf("unexpected tail source=%q", edge.From)
		}
	}
	if !seen {
		t.Fatal("missing inner local return flow")
	}
}
