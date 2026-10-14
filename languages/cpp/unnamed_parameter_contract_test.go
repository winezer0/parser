package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppUnnamedParametersKeepSlots rejects type spellings as names and preserves following positions.
func TestCppUnnamedParametersKeepSlots(t *testing.T) {
	const source = `struct Item {};
void consume(int, const Item&, int value) {}
`
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCppExtractorWithOptions(opts).Extract("unnamed.cpp", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, node := range result.Nodes {
			if node.Kind != basetypes.KindParam {
				continue
			}
			if node.Name != "value" {
				t.Errorf("unnamed parameter created name %q", node.Name)
				continue
			}
			found = true
			if node.Meta[basetypes.MetaPosition] != 3 {
				t.Errorf("value slot=%v want 3", node.Meta[basetypes.MetaPosition])
			}
		}
		if !found {
			t.Fatal("missing named parameter")
		}
	}
}
