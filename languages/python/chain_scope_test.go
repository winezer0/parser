package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonChainRejectsAmbiguousMethods prevents first-match return annotations from becoming evidence.
func TestPythonChainRejectsAmbiguousMethods(t *testing.T) {
	for _, tc := range []struct{ name, declarations, want string }{
		{"unique", "class Client:\n    def child(self) -> Child: pass\n", "Child"},
		{"conflict", "class Client:\n    def child(self) -> Child: pass\n    def child(self) -> Other: pass\n", ""},
		{"missing", "class Client:\n    def child(self) -> Child: pass\n    def child(self): pass\n", ""},
		{"other-owner", "class Other:\n    def child(self) -> Wrong: pass\nclass Client:\n    def child(self) -> Child: pass\n", "Child"},
	} {
		fullOnly := pipeline.FullValueFlowOptions()
		fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				source := tc.declarations + "def run():\n    client = Client()\n    client.child().execute()\n"
				result, err := NewPythonExtractorWithOptions(options).Extract("ambiguous.py", []byte(source), nil)
				if err != nil {
					t.Fatal(err)
				}
				seen := 0
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "execute" {
						continue
					}
					seen++
					got, _ := edge.Meta[basetypes.MetaChainType].(string)
					if got != tc.want || edge.Line != strings.Count(source, "\n") || edge.SourceCol != 5 {
						t.Errorf("unexpected chain edge: %+v; want %q", edge, tc.want)
					}
				}
				if seen != 1 {
					t.Fatalf("calls=%d", seen)
				}
			})
		}
	}
}

// TestPythonChainUsesScopedRoot prevents another function from supplying the chain receiver type.
func TestPythonChainUsesScopedRoot(t *testing.T) {
	const source = `class Client:
    def child(self) -> Child: pass
def known():
    client = Client()
    client.child().execute()
def unknown(client):
    client.child().execute()
def replaced():
    client = Client()
    client = unknown_factory()
    client.child().execute()
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{
		"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly,
	} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("chain.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "execute" {
					continue
				}
				seen[edge.Line]++
				want := ""
				if edge.Line == 5 {
					want = "Child"
				}
				if got, _ := edge.Meta[basetypes.MetaChainType].(string); got != want {
					t.Errorf("line=%d chain=%q want=%q", edge.Line, got, want)
				}
			}
			for _, line := range []int{5, 7, 11} {
				if seen[line] != 1 {
					t.Errorf("line=%d count=%d", line, seen[line])
				}
			}
		})
	}
}
