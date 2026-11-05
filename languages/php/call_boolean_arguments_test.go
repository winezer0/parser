package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPCallBooleanArgumentEvidence(t *testing.T) {
	const source = `<?php
function sample($dynamic) {
    normal($dynamic, true, FALSE, (true), CURLOPT_RETURNTRANSFER);
    named(flag: true);
    unpack(...$dynamic);
    computed(true && $dynamic);
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("boolean.php", []byte(source), nil)
	require.NoError(t, err)
	var normal, named, unpack, computed *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		switch basetypes.ToNodeFromID(edge.To).Name {
		case "normal":
			normal = edge
		case "named":
			named = edge
		case "unpack":
			unpack = edge
		case "computed":
			computed = edge
		}
	}
	require.NotNil(t, normal)
	require.NotNil(t, named)
	require.NotNil(t, unpack)
	require.NotNil(t, computed)
	value, known := basetypes.CallArgumentBoolean(normal.Meta, 2)
	require.True(t, known)
	require.True(t, value)
	symbol, known := basetypes.CallArgumentSymbol(normal.Meta, 5)
	require.True(t, known)
	require.Equal(t, "CURLOPT_RETURNTRANSFER", symbol)
	value, known = basetypes.CallArgumentBoolean(normal.Meta, 3)
	require.True(t, known)
	require.False(t, value)
	value, known = basetypes.CallArgumentBoolean(normal.Meta, 4)
	require.True(t, known)
	require.True(t, value)
	for _, edge := range []*basetypes.Edge{named, unpack, computed} {
		_, known = basetypes.CallArgumentBoolean(edge.Meta, 1)
		require.False(t, known)
		_, known = basetypes.CallArgumentSymbol(edge.Meta, 1)
		require.False(t, known)
	}
}
