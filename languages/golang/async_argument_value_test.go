package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoroutineLoopReplayLocalBinding preserves local identities in replayed closures.
func TestGoroutineLoopReplayLocalBinding(t *testing.T) {
	src := []byte(`package main
func run(values []string) {
    for _, outer := range values {
        go func() {
            for _, inner := range values { println(outer, inner) }
        }()
    }
}`)
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			extractor := NewGoExtractor()
			if full {
				extractor = NewGoExtractorWithOptions(pipeline.FullValueFlowOptions())
			}
			result, err := extractor.Extract("main.go", src, nil)
			require.NoError(t, err)
			var innerID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindLocal && node.Name == "inner" {
					require.Empty(t, innerID, "replay must not duplicate the declaration")
					innerID = node.ID
				}
			}
			require.NotEmpty(t, innerID)
			found := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.From == innerID {
					found = true
				}
			}
			require.True(t, found, "replayed local must remain bound at its use")
		})
	}
}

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
