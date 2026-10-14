package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppSameLineCallResultsKeepDistinctSites checks call result positions.
func TestCppSameLineCallResultsKeepDistinctSites(t *testing.T) {
	const source = `int source(int value) { return value; }
void run(int value) { auto first = source(value); auto second = source(value); }
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), fullOnly} {
		result, err := NewCppExtractorWithOptions(options).Extract("same-line-result.cpp", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		cols := map[int]bool{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 2 {
				cols[edge.SourceCol] = true
			}
		}
		if len(cols) != 2 || cols[0] {
			t.Fatalf("same-line return positions=%v, want two nonzero columns", cols)
		}
	}
}
