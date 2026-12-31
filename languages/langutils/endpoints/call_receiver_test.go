package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestRefineCallReceiverValues rejects ambiguous sites and keeps caller-selected identities owned by the endpoint boundary.
func TestRefineCallReceiverValues(t *testing.T) {
	site := basetypes.CallFact{Caller: "owner", CallLine: 3, CallCol: 5, ReceiverContentValues: []string{"actual-instance", "content-read"}}
	for _, test := range []struct {
		name  string
		count int
		want  bool
	}{{"absent", 0, false}, {"unique", 1, true}, {"ambiguous", 2, false}} {
		t.Run(test.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			for range test.count {
				result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 5})
			}
			result.Edges = append(result.Edges, nil, &basetypes.Edge{From: "other", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 5})
			values := []string{"actual-instance"}
			require.Equal(t, test.want, RefineCallReceiverValues(result, site, values))
			values[0] = "mutated"
			if test.want {
				require.Equal(t, []string{"actual-instance"}, basetypes.CallReceiverValues(result.Edges[0].Meta))
				require.Equal(t, []string{"actual-instance", "content-read"}, basetypes.CallReceiverContentValues(result.Edges[0].Meta))
				require.True(t, RefineCallReceiverValues(result, site, []string{"replacement"}))
				require.Equal(t, []string{"replacement"}, basetypes.CallReceiverValues(result.Edges[0].Meta))
			}
		})
	}
	for _, invalid := range []basetypes.CallFact{{}, {Caller: "owner", CallLine: 3}, {Caller: "owner", CallCol: 5}} {
		require.False(t, RefineCallReceiverValues(&basetypes.ExtractionResult{}, invalid, []string{"value"}))
	}
	require.False(t, RefineCallReceiverValues(nil, site, []string{"value"}))
	require.False(t, RefineCallReceiverValues(&basetypes.ExtractionResult{}, site, nil))
}

// TestRefineCallResultReceiverValues preserves exact occurrence identity and rejects ambiguity.
func TestRefineCallResultReceiverValues(t *testing.T) {
	site := basetypes.CallFact{Caller: "owner", Callee: "callee", CallLine: 3, CallCol: 5}
	for _, count := range []int{0, 1, 2} {
		result := &basetypes.ExtractionResult{}
		for range count {
			result.Edges = append(result.Edges, &basetypes.Edge{From: "callee", To: "target", Kind: basetypes.EdgeReturnsTo, Line: 3, SourceCol: 5, Meta: map[string]any{basetypes.MetaCallerCallable: "owner"}})
		}
		result.Edges = append(result.Edges, &basetypes.Edge{From: "callee", To: "target", Kind: basetypes.EdgeReturnsTo, Line: 3, SourceCol: 5, Meta: map[string]any{basetypes.MetaCallerCallable: "other"}})
		values := []string{"receiver"}
		require.Equal(t, count == 1, RefineCallResultReceiverValues(result, site, "target", values))
		values[0] = "changed"
		if count == 1 {
			require.Equal(t, []string{"receiver"}, basetypes.CallReceiverValues(result.Edges[0].Meta))
		}
		require.Empty(t, basetypes.CallReceiverValues(result.Edges[len(result.Edges)-1].Meta))
	}
	require.False(t, RefineCallResultReceiverValues(nil, site, "target", []string{"receiver"}))
	require.False(t, RefineCallResultReceiverValues(&basetypes.ExtractionResult{}, site, "target", nil))
}

// TestMergeCoincidentCallReceivers preserves ambiguous values without crossing call identities.
func TestMergeCoincidentCallReceivers(t *testing.T) {
	site := basetypes.CallFact{Caller: "owner", Callee: "then", CallLine: 3, CallCol: 5}
	first := &basetypes.Edge{From: "owner", To: "then", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 5, Meta: map[string]any{basetypes.MetaCallReceiverValues: []string{"a"}}}
	second := &basetypes.Edge{From: "owner", To: "then", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 5}
	others := []*basetypes.Edge{
		{From: "other", To: "then", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 5},
		{From: "owner", To: "other", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 5},
		{From: "owner", To: "then", Kind: basetypes.EdgeCalls, Line: 4, SourceCol: 5},
		{From: "owner", To: "then", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 6},
	}
	result := &basetypes.ExtractionResult{Edges: append([]*basetypes.Edge{first}, others...)}
	values := []string{"b", "a", ""}
	require.False(t, MergeCoincidentCallReceivers(result, site, values))
	result.Edges = append(result.Edges, second)
	require.True(t, MergeCoincidentCallReceivers(result, site, values))
	values[0] = "changed"
	require.Equal(t, []string{"b", "a"}, basetypes.CallReceiverValues(first.Meta))
	require.Equal(t, []string{"b", "a"}, basetypes.CallReceiverValues(second.Meta))
	first.Meta[basetypes.MetaCallReceiverValues].([]string)[0] = "changed"
	require.Equal(t, []string{"b", "a"}, basetypes.CallReceiverValues(second.Meta))
	for _, edge := range others {
		require.Empty(t, basetypes.CallReceiverValues(edge.Meta))
	}
	require.False(t, MergeCoincidentCallReceivers(nil, site, values))
	require.False(t, MergeCoincidentCallReceivers(result, site, nil))
}
