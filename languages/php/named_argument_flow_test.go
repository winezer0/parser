package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPNamedArgumentFlowKeepsSlot checks named argument provenance across flow modes.
func TestPHPNamedArgumentFlowKeepsSlot(t *testing.T) {
	const source = `<?php
function sink($value) {}
function run($input) { sink(value: $input); }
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
			result, err := NewPHPExtractorWithOptions(mode.opts).Extract("named.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf || edge.Line != 3 {
					continue
				}
				from := basetypes.ToNodeFromID(edge.From)
				to := basetypes.ToNodeFromID(edge.To)
				if from.Name == "input" && to.Name == "sink" {
					if edge.Meta[basetypes.MetaArgIndex] != 1 {
						t.Errorf("argument slot=%#v", edge.Meta)
					}
					count++
				}
			}
			if count != 1 {
				t.Errorf("named argument edges=%d", count)
			}
		})
	}
}
