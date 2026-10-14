package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSWrappedCallsKeepArgumentTargets checks type and grouping wrappers in full flow.
func TestTSWrappedCallsKeepArgumentTargets(t *testing.T) {
	tests := []struct {
		name string
		call string
	}{
		{"generic", "callee<string>(input)"},
		{"parenthesized", "(callee)(input)"},
		{"non_null", "callee!(input)"},
		{"type_assertion", "(callee as Function)(input)"},
		{"satisfies", "(callee satisfies Function)(input)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte("function callee(value: string): string { return value; }\nfunction driver(input: string) { return " + tc.call + "; }")
			options := pipeline.FullValueFlowOptions()
			options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			result, err := NewTypeScriptExtractorWithOptions(options).Extract("wrapped.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 2 {
					continue
				}
				if basetypes.ToNodeFromID(edge.From).Name == "input" && basetypes.ToNodeFromID(edge.To).Name == "callee" {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing input -> callee arg_of for %s", tc.call)
			}
		})
	}
}
