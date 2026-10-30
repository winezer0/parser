package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonRepeatedSignaturesKeepDeclarationOwners preserves each source declaration and its facts.
func TestPythonRepeatedSignaturesKeepDeclarationOwners(t *testing.T) {
	const source = `class Client:
    def child(self, first: A) -> First:
        sink(first)
    def child(self, second: B, extra: C) -> Second:
        sink(second)
def make(first: A) -> First:
    sink(first)
def make(second: B, extra: C) -> Second:
    sink(second)
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full-only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewPythonExtractorWithOptions(options).Extract("repeated.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owners := map[string]int{}
			want := map[int]string{2: "First", 4: "Second", 6: "First", 8: "Second"}
			seen := map[int]int{}
			for _, node := range result.Nodes {
				if node.Name != "child" && node.Name != "make" {
					continue
				}
				owners[node.ID] = node.StartLine
				seen[node.StartLine]++
				if node.Meta[basetypes.MetaReturnType] != want[node.StartLine] {
					t.Errorf("return annotation: %+v", node)
				}
			}
			returns, calls, params := map[int]int{}, map[int]int{}, map[int]int{}
			for _, edge := range result.Edges {
				if line := owners[edge.From]; line != 0 {
					if edge.Kind == basetypes.EdgeReturns {
						returns[line]++
						if basetypes.ToNodeFromID(edge.To).Name != want[line] {
							t.Errorf("wrong return: %+v", edge)
						}
					}
					if edge.Kind == basetypes.EdgeCalls {
						calls[line]++
						if edge.Line != line+1 || basetypes.ToNodeFromID(edge.To).Name != "sink" {
							t.Errorf("wrong call owner: %+v", edge)
						}
					}
				}
				if edge.Kind == basetypes.EdgeParamOf {
					params[owners[edge.To]]++
				}
			}
			for line := range want {
				wantParams := 1
				if line == 4 || line == 8 {
					wantParams = 2
				}
				if line == 2 || line == 4 {
					wantParams++
				}
				if seen[line] != 1 || returns[line] != 1 || calls[line] != 1 || params[line] != wantParams {
					t.Errorf("line=%d nodes=%d returns=%d calls=%d params=%d", line, seen[line], returns[line], calls[line], params[line])
				}
			}
		})
	}
}
