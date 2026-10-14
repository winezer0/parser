package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustFullOnlyWrappedParameterReturns checks direct expression wrappers.
func TestRustFullOnlyWrappedParameterReturns(t *testing.T) {
	cases := []struct{ name, source string }{
		{"parenthesized", `fn wrapped(value: i32) -> i32 { return (value); }`},
		{"negative", `fn wrapped(value: i32) -> i32 { return -value; }`},
		{"dereference", `fn wrapped(value: &i32) -> i32 { return *value; }`},
		{"binary", `fn wrapped(value: i32) -> i32 { return value + 1; }`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			options := pipeline.FullValueFlowOptions()
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewRustExtractorWithOptions(options).Extract(test.name+".rs", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, param := "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "wrapped" {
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
			t.Fatalf("missing %s parameter return flow", test.name)
		})
	}
}
