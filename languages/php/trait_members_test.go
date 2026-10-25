package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestTraitMembersRetainExactOwnership preserves trait declarations and body call owners.
func TestTraitMembersRetainExactOwnership(t *testing.T) {
	const source = `<?php namespace Demo; trait Logger { abstract public function log($value); public function alert($value) { $this->log($value); } }`
	result, err := NewPHPExtractor().Extract("trait.php", []byte(source), nil)
	require.NoError(t, err)
	if result.Tree != nil {
		t.Cleanup(result.Tree.Close)
	}
	methods := map[string]*basetypes.Node{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			methods[node.Name] = node
		}
	}
	require.Contains(t, methods, "log")
	require.Contains(t, methods, "alert")
	require.Equal(t, "demo\\logger", methods["log"].TypeName)
	require.Equal(t, "demo\\logger", methods["alert"].TypeName)
	var calls []*basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			calls = append(calls, edge)
		}
	}
	require.Len(t, calls, 1)
	require.Equal(t, methods["alert"].ID, calls[0].From)
}
