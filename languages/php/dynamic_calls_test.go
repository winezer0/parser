package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPHPDynamicMemberAndCallbackCallsEmitFacts(t *testing.T) {
	result, err := NewPHPExtractor().Extract("dynamic.php", []byte(`<?php
function invoke($obj, $name) { $obj->$name(); call_user_func("run"); }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	mechanisms := map[string]bool{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		if mechanism, ok := edge.Meta[basetypes.MetaDynamicMechanism].(string); ok {
			mechanisms[mechanism] = true
		}
	}
	if !mechanisms[string(basetypes.DynamicMechanismDynamicProperty)] || !mechanisms[string(basetypes.DynamicMechanismFunctionPointer)] {
		t.Fatalf("dynamic mechanisms = %#v", mechanisms)
	}
}
