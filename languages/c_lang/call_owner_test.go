package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSameLineCallsUseEnclosingFunction keeps calls with their AST owner.
func TestCSameLineCallsUseEnclosingFunction(t *testing.T) {
	source := []byte(`void target_a(void); void target_b(void);
void first(void) { target_a(); } void second(void) { target_b(); }
`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("calls.c", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"first": "target_a", "second": "target_b"}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeCalls {
				continue
			}
			caller := basetypes.ToNodeFromID(edge.From).Name
			callee, ok := want[caller]
			if !ok {
				continue
			}
			if got := basetypes.ToNodeFromID(edge.To).Name; got != callee {
				t.Errorf("%s calls %s, want %s", caller, got, callee)
			}
			delete(want, caller)
		}
		if len(want) != 0 {
			t.Errorf("missing calls: %v", want)
		}
	}
}
