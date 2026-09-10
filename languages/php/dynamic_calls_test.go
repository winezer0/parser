package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestPHPDynamicMemberAndCallbackCallsEmitFacts(t *testing.T) {
	result, err := NewPHPExtractor().Extract("dynamic.php", []byte(`<?php
function invoke($obj, $name, $closure) { $obj->$name(); call_user_func("run"); call_user_func($closure); }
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
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Mechanism == basetypes.DynamicMechanismDynamicProperty && fact.KeyKind != basetypes.DynamicKeyUnknown {
			t.Fatalf("dynamic member key kind = %s, want unknown", fact.KeyKind)
		}
	}
	if !mechanisms[string(basetypes.DynamicMechanismDynamicProperty)] || !mechanisms[string(basetypes.DynamicMechanismFunctionPointer)] {
		t.Fatalf("dynamic mechanisms = %#v", mechanisms)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismFunctionPointer) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key == "" && fact.KeyKind == basetypes.DynamicKeyUnknown && basetypes.IsUnresolvedTarget(edge.To) {
			return
		}
	}
	t.Fatal("unknown callback dynamic fact not found")
}
