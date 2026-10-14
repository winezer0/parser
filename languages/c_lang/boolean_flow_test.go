package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCBooleanLiteralsFlowToLocals checks both grammar literals in both flow stages.
func TestCBooleanLiteralsFlowToLocals(t *testing.T) {
	source := []byte(`void run(void) { _Bool yes = true; _Bool no = false; }`)
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewCExtractorWithOptions(options).Extract("bool.c", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"yes": "true", "no": "false"}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeValueFlow {
				continue
			}
			target := basetypes.ToNodeFromID(edge.To)
			value, ok := want[target.Name]
			if !ok {
				continue
			}
			if source := basetypes.ToNodeFromID(edge.From); source.NodeKind != basetypes.KindConstant || source.Name != value {
				t.Errorf("%s source = %#v, want %s literal", target.Name, source, value)
			}
			delete(want, target.Name)
		}
		if len(want) != 0 {
			t.Errorf("missing literal flows: %v", want)
		}
	}
}
