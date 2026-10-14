package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPParenthesizedAssignmentFlowIsNotDuplicated checks Base and Full stage ownership.
func TestPHPParenthesizedAssignmentFlowIsNotDuplicated(t *testing.T) {
	const source = `<?php
function run($input) { $value = ($input); }
`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("parenthesized.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil && (node.Kind == basetypes.KindParam || node.Kind == basetypes.KindLocal) {
			ids[node.Name] = node.ID
		}
	}
	count := 0
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeValueFlow && edge.From == ids["input"] && edge.To == ids["value"] {
			count++
		}
	}
	if ids["input"] == "" || ids["value"] == "" || count != 1 {
		t.Errorf("ids=%#v parenthesized flows=%d", ids, count)
	}
}
