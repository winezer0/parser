package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonFactoryChainRequiresVisibleDefinition rejects unrelated and shadowed return annotations.
func TestPythonFactoryChainRequiresVisibleDefinition(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"visible", "def make() -> Product: pass\ndef run():\n    make().execute()\n", "Product"},
		{"parameter", "def make() -> Product: pass\ndef run(make):\n    make().execute()\n", ""},
		{"assignment", "def make() -> Product: pass\ndef run():\n    make = other\n    make().execute()\n", ""},
		{"sibling", "def unrelated():\n    def make() -> Product: pass\ndef run():\n    make().execute()\n", ""},
		{"method", "class Factory:\n    def make(self) -> Product: pass\ndef run():\n    make().execute()\n", ""},
		{"duplicate", "def make() -> Product: pass\ndef make() -> Other: pass\ndef run():\n    make().execute()\n", ""},
		{"nested", "def run():\n    def make() -> Product: pass\n    make().execute()\n", "Product"},
		{"class-shadow", "def make() -> Product: pass\nclass make: pass\ndef run():\n    make().execute()\n", ""},
		{"import-shadow", "def make() -> Product: pass\ndef run():\n    from external import make\n    make().execute()\n", ""},
		{"conditional", "def make() -> Product: pass\nif flag:\n    def make() -> Other: pass\ndef run():\n    make().execute()\n", ""},
		{"decorated", "@decorate\ndef make() -> Product: pass\ndef run():\n    make().execute()\n", ""},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
	} {
		for _, tc := range cases {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				result, err := NewPythonExtractorWithOptions(options).Extract("factory.py", []byte(tc.source), nil)
				if err != nil {
					t.Fatal(err)
				}
				seen := 0
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "execute" {
						continue
					}
					seen++
					if got, _ := edge.Meta[basetypes.MetaChainType].(string); got != tc.want {
						t.Errorf("chain=%q want=%q", got, tc.want)
					}
				}
				if seen != 1 {
					t.Fatalf("calls=%d", seen)
				}
			})
		}
	}
}
