package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPCallLiteralSources checks typed literal provenance for call arguments.
func TestPHPCallLiteralSources(t *testing.T) {
	const source = `<?php
function sink($value) {}
function run() {
    sink(3.14);
    sink(true);
    sink(null);
    sink('text');
}
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("literals.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]string{4: "3.14", 5: "true", 6: "null", 7: "'text'"}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf || want[edge.Line] == "" {
					continue
				}
				from := basetypes.ToNodeFromID(edge.From)
				if from.Name == want[edge.Line] && edge.Meta[basetypes.MetaArgIndex] == 1 {
					seen[edge.Line] = true
				}
			}
			for line, literal := range want {
				if !seen[line] {
					t.Errorf("missing %s argument on line %d", literal, line)
				}
			}
		})
	}
}
