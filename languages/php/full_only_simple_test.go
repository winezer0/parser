package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPFullOnlyKeepsSimpleParameterFlow checks independent full-flow execution.
func TestPHPFullOnlyKeepsSimpleParameterFlow(t *testing.T) {
	const source = `<?php
function sink($value) {}
function run($input) {
    $local = $input;
    sink($local);
}
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPHPExtractorWithOptions(options).Extract("full_only_simple.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var parameterID, localID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			parameterID = node.ID
		}
		if node.Kind == basetypes.KindLocal && node.Name == "local" {
			localID = node.ID
		}
	}
	if parameterID == "" || localID == "" {
		t.Fatalf("missing parameter/local: %q %q", parameterID, localID)
	}
	var assignment, argument bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.From == parameterID && edge.To == localID && edge.Line == 4 {
			assignment = true
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == localID && edge.Line == 5 && edge.Meta[basetypes.MetaArgIndex] == 1 {
			target := basetypes.ToNodeFromID(edge.To)
			if target.Name == "sink" || target.Method == "sink" {
				argument = true
			}
		}
	}
	if !assignment || !argument {
		t.Errorf("full-only simple flow: assignment=%v argument=%v", assignment, argument)
	}
}
