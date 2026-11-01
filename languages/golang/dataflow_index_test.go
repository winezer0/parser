package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoDataflowIndexedAssignmentKeepsContainerTarget verifies element writes retain their container binding.
func TestGoDataflowIndexedAssignmentKeepsContainerTarget(t *testing.T) {
	const source = `package sample
func update(input string, values []string) {
	values[0] = input
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, test := range []struct {
		name    string
		extract *pipeline.ExtractPipeline
	}{
		{name: "default", extract: NewGoExtractor()},
		{name: "full_only", extract: NewGoExtractorWithOptions(fullOnly)},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extract.Extract("index.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow || edge.Line != 3 {
					continue
				}
				if strings.Contains(edge.From, "::[input]::[") && strings.Contains(edge.To, "::[values]::[") {
					if edge.Meta[basetypes.MetaCandidate] != true {
						t.Fatalf("indexed assignment is not marked candidate: %+v", edge)
					}
					return
				}
			}
			t.Fatalf("missing indexed-assignment value_flow; edges=%#v", result.Edges)
		})
	}
}
