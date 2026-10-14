package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustBlockInitializerKeepsInnerTailSource checks let initialization order.
func TestRustBlockInitializerKeepsInnerTailSource(t *testing.T) {
	const source = `fn run(input: i32) -> i32 {
    let value = { let shadow = input; shadow };
    return value;
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("block_init.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal {
			locals[node.Name] = node.ID
		}
	}
	if locals["shadow"] == "" || locals["value"] == "" {
		t.Fatalf("locals=%v", locals)
	}
	seen := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == locals["shadow"] && edge.To == locals["value"] {
			seen = true
		}
	}
	if !seen {
		t.Fatal("missing block tail to initialized local flow")
	}
}

// TestRustShadowInitializerReadsPreviousBinding checks `let x = use(x)` order.
func TestRustShadowInitializerReadsPreviousBinding(t *testing.T) {
	const source = `fn sink(value: i32) -> i32 { value }
fn run(input: i32) {
    let value = input;
    let value = sink(value);
}`
	result, err := NewRustExtractor().Extract("shadow_init.rs", []byte(source), nil)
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
	seen := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 {
			continue
		}
		seen = true
		if edge.From != locals[3] {
			t.Errorf("initializer argument=%q, want prior binding %q", edge.From, locals[3])
		}
	}
	if !seen {
		t.Fatal("missing initializer call argument")
	}
}
