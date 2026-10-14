package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyExpressionReturnsKeepParameterSource checks expression wrappers.
func TestRustFullOnlyExpressionReturnsKeepParameterSource(t *testing.T) {
	for _, test := range []struct{ name, source string }{
		{"array", `fn run(value: i32) -> [i32; 2] { return [value, value]; }`},
		{"block", `fn run(value: i32) -> i32 { return { value }; }`},
		{"reference", `fn run(value: i32) -> &i32 { return &value; }`},
		{"await", `async fn run(value: i32) -> i32 { return async { value }.await; }`},
		{"tuple", `fn run(value: i32) -> (i32, i32) { return (value, value); }`},
		{"binary", `fn run(value: i32) -> i32 { return value + value; }`},
		{"unary", `fn run(value: i32) -> i32 { return -value; }`},
		{"deref", `fn run(value: &i32) -> i32 { return *value; }`},
		{"struct", `struct Item { value: i32 } fn run(value: i32) -> Item { return Item { value }; }`},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewRustExtractorWithOptions(options).Extract(test.name+".rs", []byte(test.source), nil)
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
			seen := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == owner {
					if edge.From == param {
						seen = true
					} else {
						t.Errorf("unexpected return source=%q", edge.From)
					}
				}
			}
			if !seen {
				t.Fatal("missing parameter return flow")
			}
		})
	}
}
