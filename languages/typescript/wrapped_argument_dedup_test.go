package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSWrappedSimpleArgumentsDoNotDuplicateFullFlow checks Base/Full handoff.
func TestTSWrappedSimpleArgumentsDoNotDuplicateFullFlow(t *testing.T) {
	tests := []struct {
		name, expression, prefix string
	}{
		{"grouped", "(input)", "function"},
		{"non_null", "input!", "function"},
		{"awaited", "await input", "async function"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("function sink(value: string) {}\n" + tc.prefix + " run(input: string) { sink(" + tc.expression + "); }")
			result, err := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("wrapped-argument.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
					if basetypes.ToNodeFromID(edge.From).Name != "input" || edge.Meta[basetypes.MetaArgIndex] != 1 {
						t.Fatalf("wrapped argument edge=%v", edge)
					}
					count++
				}
			}
			if count != 1 {
				t.Fatalf("%s arg_of count=%d, want 1", tc.expression, count)
			}
		})
	}
}
