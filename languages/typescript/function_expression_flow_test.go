package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSFunctionExpressionFlowModes checks call and argument ownership in each flow mode.
func TestTSFunctionExpressionFlowModes(t *testing.T) {
	src := []byte(`function outer(input: string) {
  const nested = function(value: string) {
    const local = value;
    sink(local);
    return local;
  };
  return nested(input);
}`)
	modes := map[string]pipeline.ExtractOptions{
		"default":   pipeline.DefaultExtractOptions(),
		"full":      pipeline.FullValueFlowOptions(),
		"full-only": pipeline.FullValueFlowOptions(),
	}
	fullOnly := modes["full-only"]
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	modes["full-only"] = fullOnly
	for name, opts := range modes {
		t.Run(name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(opts).Extract("function-flow.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			closureID := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure && node.StartLine == 2 {
					closureID = node.ID
				}
			}
			if closureID == "" {
				t.Fatal("missing function expression closure")
			}
			var call, argument bool
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "sink" && edge.Line == 4 {
					if edge.From != closureID {
						t.Fatalf("sink call owner=%q, want closure %q", edge.From, closureID)
					}
					call = true
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 && strings.Contains(edge.From, "[local]") && strings.Contains(edge.To, "[sink]") {
					argument = true
				}
			}
			if !call || !argument {
				t.Fatalf("call=%v arg_of=%v", call, argument)
			}
		})
	}
}
