package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPCompositeBuiltinMembersDoNotBecomeNominalTargets checks union reference evidence.
func TestPHPCompositeBuiltinMembersDoNotBecomeNominalTargets(t *testing.T) {
	const source = `<?php
function choose(int|User|null $value): User|false { return $value; }
`
	result, err := NewPHPExtractor().Extract("composite_builtin.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	targets := map[string]int{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReferences || edge.Meta[basetypes.MetaRefContext] != basetypes.RefContextType {
			continue
		}
		targets[basetypes.ToNodeFromID(edge.To).Name]++
	}
	if len(targets) != 1 || targets["User"] != 2 {
		t.Errorf("type references=%#v", targets)
	}
}
