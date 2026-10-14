package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSFullOnlyExpressionArgumentsPreserveSources checks expression operand flow.
func TestTSFullOnlyExpressionArgumentsPreserveSources(t *testing.T) {
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	tests := []struct {
		name, expression string
		want             map[string]bool
	}{
		{"addition", "left + right", map[string]bool{"left": true, "right": true}},
		{"logical", "left ?? right", map[string]bool{"left": true, "right": true}},
		{"unary", "!left", map[string]bool{"left": true}},
		{"array", "[left, right]", map[string]bool{"left": true, "right": true}},
		{"object", "{first: left, second: right}", map[string]bool{"left": true, "right": true}},
		{"ternary", "flag ? left : right", map[string]bool{"left": true, "right": true}},
		{"typeof", "typeof left", map[string]bool{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("function sink(value: unknown) {}\nfunction run(flag: boolean, left: unknown, right: unknown) { sink(" + tc.expression + "); }")
			result, err := NewTypeScriptExtractorWithOptions(options).Extract("expression-sources.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Name == "sink" && edge.Line == 2 {
					got[basetypes.ToNodeFromID(edge.From).Name] = true
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("%s arg sources=%v, want %v", tc.expression, got, tc.want)
			}
			for name := range tc.want {
				if !got[name] {
					t.Errorf("%s missing source %s: %v", tc.expression, name, got)
				}
			}
		})
	}
}
