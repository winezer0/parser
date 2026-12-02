package php

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestPHPCallbackTargetUsesOnlyCallbackArgument rejects strings from ordinary arguments.
func TestPHPCallbackTargetUsesOnlyCallbackArgument(t *testing.T) {
	for _, test := range []struct {
		name, expression, key string
	}{
		{"unknown callback", `call_user_func($fn, 'unrelated')`, ""},
		{"array arguments", `call_user_func_array($fn, ['unrelated'])`, ""},
		{"nested arguments", `call_user_func($fn, make_value('unrelated'))`, ""},
		{"literal", `call_user_func('run', 'unrelated')`, "run"},
		{"array parameter", `call_user_func_array('run', ['unrelated'])`, "run"},
		{"static callback", `forward_static_call('run', 'unrelated')`, "run"},
		{"static array arguments", `forward_static_call_array('run', ['unrelated'])`, "run"},
		{"array callback", `call_user_func(['Handler', 'run'], 'unrelated')`, "run"},
		{"unknown array method", `call_user_func(['Handler', $method], 'unrelated')`, ""},
		{"interpolation", `call_user_func("$fn", 'unrelated')`, ""},
		{"concatenated expression", `call_user_func('run'.'other', 'unrelated')`, ""},
		{"named callback", `call_user_func(callback: 'run', value: 'unrelated')`, "run"},
		{"unknown named callback", `call_user_func(callback: $fn, value: 'unrelated')`, ""},
		{"duplicate callback", `call_user_func('run', callback: 'other')`, ""},
		{"unpacked callback", `call_user_func(...$callbacks, value: 'unrelated')`, ""},
		{"comment before callback", `call_user_func(/* 'unrelated' */ 'run', 'other')`, "run"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewPHPExtractor().Extract("callback.php", []byte("<?php function invoke($fn, $method) { "+test.expression+"; }"), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Release)
			}
			var found bool
			for _, edge := range result.Edges {
				fact := dynamicdispatch.FactFromEdge(edge)
				if fact.Mechanism != basetypes.DynamicMechanismFunctionPointer {
					continue
				}
				found = true
				require.Equal(t, test.key, fact.Key)
				if test.key == "" {
					require.Equal(t, basetypes.DynamicKeyUnknown, fact.KeyKind)
				}
			}
			require.True(t, found, "callback must retain its dynamic boundary")
		})
	}
}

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
