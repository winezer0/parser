package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCGlobalExpressionsDoNotClaimFunctionOwner prevents global initializers from creating callable edges.
func TestCGlobalExpressionsDoNotClaimFunctionOwner(t *testing.T) {
	source := []byte(`struct Point { int x; };
struct Point *point;
int target(void);
int from_call = target();
int from_field = point->x;
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("global.c", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls || edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites {
				t.Errorf("global initializer emitted function-owned edge: %#v", edge)
			}
		}
	}
}
