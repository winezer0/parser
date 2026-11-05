package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPCurlReturnTransferStateIsBounded(t *testing.T) {
	const source = `<?php
function run($input, $flag, $externalHandle) {
    $handle = curl_init($input);
    $alias = $handle;
    curl_setopt($alias, CURLOPT_RETURNTRANSFER, true);
    $returned = curl_exec($handle);
    curl_setopt($handle, CURLOPT_RETURNTRANSFER, false);
    ob_start();
    $printed = curl_exec($handle);
    $captured = ob_get_clean();
    curl_setopt($handle, CURLOPT_RETURNTRANSFER, true);
    $last = curl_exec($handle);
    curl_setopt($externalHandle, CURLOPT_RETURNTRANSFER, true);
    $unproven = curl_exec($externalHandle);
    if ($flag) { curl_setopt($handle, CURLOPT_RETURNTRANSFER, true); }
    $branch = curl_exec($handle);
    $next = curl_init($input);
    curl_setopt($next, CURLOPT_RETURNTRANSFER, true);
    mutate_handle([$next]);
    $afterMutation = curl_exec($next);
    return [$returned, $printed, $captured, $last, $unproven, $branch, $afterMutation];
}
function direct_true($input) {
    $handle = curl_init($input);
    curl_setopt($handle, CURLOPT_RETURNTRANSFER, true);
    return curl_exec($handle);
}
function direct_false($input) {
    $handle = curl_init($input);
    curl_setopt($handle, CURLOPT_RETURNTRANSFER, false);
    return curl_exec($handle);
}`

	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("curl-state.php", []byte(source), nil)
	require.NoError(t, err)

	modes := map[int]string{}
	callCounts := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != phpCurlExecFunction {
			continue
		}
		mode, _ := edge.Meta[basetypes.MetaCallContentMode].(string)
		modes[edge.Line] = mode
		callCounts[edge.Line]++
	}
	require.Equal(t, map[int]string{
		6:  basetypes.CallContentModeReturn,
		9:  basetypes.CallContentModeOutput,
		12: basetypes.CallContentModeReturn,
		14: "",
		16: "",
		20: "",
		26: basetypes.CallContentModeReturn,
		31: basetypes.CallContentModeOutput,
	}, modes)
	for line := range modes {
		require.Equal(t, 1, callCounts[line], "call edge at line %d must be merged by the standard emitter", line)
	}

	var returned, printedResult, directlyReturned bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		if edge.Line == 6 {
			returned = true
		}
		if edge.Line == 9 {
			printedResult = true
		}
		if edge.Line == 26 {
			directlyReturned = true
		}
	}
	require.True(t, returned, "true RETURNTRANSFER must retain the call-result binding")
	require.False(t, printedResult, "false RETURNTRANSFER must not bind response content to curl_exec's boolean result")
	require.True(t, directlyReturned, "return curl_exec() must retain a true-mode call-result binding")
	for _, edge := range result.Edges {
		require.False(t, edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 31, "false mode must not bind body content to a direct return")
	}
}

func TestPHPCurlSetOptArraySupportsBoundedLiteralOptions(t *testing.T) {
	const source = `<?php
function short_true($input) {
    $handle = curl_init($input);
    curl_setopt_array($handle, [CURLOPT_RETURNTRANSFER => true]);
    return curl_exec($handle);
}
function long_false($input) {
    $handle = curl_init($input);
    curl_setopt_array($handle, array(CURLOPT_RETURNTRANSFER => false));
    return curl_exec($handle);
}
function multiple_options_with_timeout_are_return($input) {
    $handle = curl_init($input);
    curl_setopt_array($handle, [CURLOPT_RETURNTRANSFER => true, CURLOPT_TIMEOUT => 5]);
    return curl_exec($handle);
}
function timeout_array_preserves_mode($input) {
    $handle = curl_init($input);
    curl_setopt($handle, CURLOPT_RETURNTRANSFER, true);
    curl_setopt_array($handle, [CURLOPT_TIMEOUT => 5]);
    return curl_exec($handle);
}
function output_override_is_unknown($input, $output) {
    $handle = curl_init($input);
    curl_setopt_array($handle, [CURLOPT_RETURNTRANSFER => true, CURLOPT_FILE => $output]);
    return curl_exec($handle);
}
function dynamic_value_is_unknown($input) {
    $handle = curl_init($input);
    curl_setopt_array($handle, [CURLOPT_RETURNTRANSFER => $input === 'yes']);
    return curl_exec($handle);
}
function conditional_configuration_is_unknown($input) {
    $handle = curl_init($input);
    if ($input) { curl_setopt_array($handle, [CURLOPT_RETURNTRANSFER => false]); }
    return curl_exec($handle);
}`

	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("curl-array-state.php", []byte(source), nil)
	require.NoError(t, err)

	modes := map[int]string{}
	callCounts := map[int]int{}
	returnResults := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == phpCurlExecFunction {
			mode, _ := edge.Meta[basetypes.MetaCallContentMode].(string)
			modes[edge.Line] = mode
			callCounts[edge.Line]++
		}
		if edge.Kind == basetypes.EdgeReturnsTo {
			returnResults[edge.Line] = true
		}
	}
	require.Equal(t, map[int]string{
		5:  basetypes.CallContentModeReturn,
		10: basetypes.CallContentModeOutput,
		15: basetypes.CallContentModeReturn,
		21: basetypes.CallContentModeReturn,
		26: "",
		31: "",
		36: "",
	}, modes)
	for line := range modes {
		require.Equal(t, 1, callCounts[line], "call edge at line %d must be merged by the standard emitter", line)
	}
	require.True(t, returnResults[5], "true RETURNTRANSFER array must bind curl_exec's body")
	require.False(t, returnResults[10], "false RETURNTRANSFER array must not bind response content to the boolean result")
	require.True(t, returnResults[15], "literal timeout must not prevent a recognized return mode")
	require.True(t, returnResults[21], "a timeout-only array must preserve known return mode")
	require.True(t, returnResults[26], "an alternate output sink must retain the conservative result candidate")
	require.True(t, returnResults[31], "dynamic array values must retain the conservative result candidate")
	require.True(t, returnResults[36], "conditional array configuration must retain the conservative result candidate")
}
