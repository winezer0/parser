package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoroutineLiteralArgumentCandidates checks scalar and channel argument ownership.
func TestGoroutineLiteralArgumentCandidates(t *testing.T) {
	src := []byte(`package main
func run(input string, ch chan string) {
    go func(value string, out chan string) { out <- value }(input, ch)
}`)
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("main.go", src, nil)
	require.NoError(t, err)
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam {
			ids[node.Name] = node.ID
		}
	}
	for _, name := range []string{"input", "ch", "value", "out"} {
		require.NotEmpty(t, ids[name], name)
	}
	for _, pair := range [][2]string{{"input", "value"}, {"ch", "out"}} {
		found := false
		for _, edge := range result.Edges {
			if edge.From == ids[pair[0]] && edge.To == ids[pair[1]] && edge.Kind == basetypes.EdgeValueFlow && edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionAsync {
				found = true
				require.Equal(t, true, edge.Meta[basetypes.MetaCandidate])
			}
		}
		require.True(t, found, "%s -> %s", pair[0], pair[1])
	}
}

// TestOpaqueMutableArgumentRetainsCandidate tests unknown writes followed by a field read.
func TestOpaqueMutableArgumentRetainsCandidate(t *testing.T) {
	src := []byte(`package main
type response struct { body string }
func external(string, *response)
func run(input string) string {
    value := &response{}
    external(input, value)
    return value.body
}`)
	result, err := NewGoExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("main.go", src, nil)
	require.NoError(t, err)
	found := false
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionOpaqueOutput {
			found = true
			require.Equal(t, true, edge.Meta[basetypes.MetaCandidate])
		}
	}
	require.True(t, found, "unknown mutable calls must retain a candidate value flow")
}
