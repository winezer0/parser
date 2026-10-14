package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPHPFullOnlyCallExpressionSources checks constructor, static, and member result provenance.
func TestPHPFullOnlyCallExpressionSources(t *testing.T) {
	const source = `<?php
class Service {
    static function make($x) { return new Service(); }
    function run($x) { return $x; }
}
function sink($value) {}
function consume($input) {
    sink(new Service());
    sink(Service::make($input));
    $p = new Service();
    sink($p->run($input));
}
`
	opts := pipeline.FullValueFlowOptions()
	opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPHPExtractorWithOptions(opts).Extract("call_sources.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]struct {
		kind basetypes.NodeKind
		name string
	}{
		8:  {basetypes.KindType, "Service"},
		9:  {basetypes.KindMethod, "make"},
		11: {basetypes.KindMethod, "run"},
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		expected, ok := want[edge.Line]
		if !ok || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		if from.NodeKind != expected.kind || from.Name != expected.name && from.Method != expected.name {
			t.Errorf("line %d source=%#v", edge.Line, from)
		}
		seen[edge.Line] = true
	}
	for line := range want {
		if !seen[line] {
			t.Errorf("missing sink provenance on line %d", line)
		}
	}
}
