package php

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestPHPCallSymbolFileLocalLexicalState(t *testing.T) {
	const source = `<?php
namespace Example;
const LOCAL_OPTION = 1;
function run() {
    sink(LOCAL_OPTION);
    sink(ABSENT_OPTION);
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("symbols.php", []byte(source), nil)
	require.NoError(t, err)
	want := map[int]string{5: basetypes.LexicalBound, 6: basetypes.LexicalAbsent}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		expected, ok := want[edge.Line]
		if !ok {
			continue
		}
		state, known := basetypes.CallArgumentSymbolLexicalState(edge.Meta, 1)
		require.True(t, known)
		require.Equal(t, expected, state)
		seen[edge.Line] = true
	}
	require.Len(t, seen, len(want))
}

func TestPHPCallSymbolDynamicIncludeIsUnknown(t *testing.T) {
	const source = `<?php
function run($path) {
    include $path;
    sink(CURLOPT_RETURNTRANSFER);
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("dynamic.php", []byte(source), nil)
	require.NoError(t, err)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		state, known := basetypes.CallArgumentSymbolLexicalState(edge.Meta, 1)
		require.True(t, known)
		require.Equal(t, basetypes.LexicalUnknown, state)
		return
	}
	t.Fatal("sink call not found")
}

func TestPHPCallSymbolImportedConstantIsBound(t *testing.T) {
	const source = `<?php
namespace Example;
use const Other\VALUE as CURLOPT_RETURNTRANSFER;
function run() {
    sink(CURLOPT_RETURNTRANSFER);
}`
	result, err := NewPHPExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("imported.php", []byte(source), nil)
	require.NoError(t, err)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		state, known := basetypes.CallArgumentSymbolLexicalState(edge.Meta, 1)
		require.True(t, known)
		require.Equal(t, basetypes.LexicalBound, state)
		return
	}
	t.Fatal("sink call not found")
}
