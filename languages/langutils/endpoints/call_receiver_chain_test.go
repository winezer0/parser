package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestReceiverRefinementDistinguishesNestedTargets selects only a unique named call at a shared start.
func TestReceiverRefinementDistinguishesNestedTargets(t *testing.T) {
	first := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "First"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	second := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "Second"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{first, second}}
	site := basetypes.CallFact{Caller: "owner", Callee: second.To, CallLine: 1, CallCol: 2}
	require.True(t, RefineCallReceiverValues(result, site, []string{"actual"}))
	require.Equal(t, []string{"actual"}, basetypes.CallReceiverValues(second.Meta))
	require.Empty(t, basetypes.CallReceiverValues(first.Meta))
	result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", To: second.To, Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2})
	require.False(t, RefineCallReceiverValues(result, site, []string{"ambiguous"}))
}

// TestReceiverRefinementUsesMethodFields distinguishes methods sharing a position.
func TestReceiverRefinementUsesMethodFields(t *testing.T) {
	first := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "load"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	second := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "then"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{first, second}}
	require.True(t, RefineCallReceiverValues(result, basetypes.CallFact{Caller: "owner", Callee: second.To, CallLine: 1, CallCol: 2}, []string{"actual"}))
	require.Empty(t, basetypes.CallReceiverValues(first.Meta))
	require.Equal(t, []string{"actual"}, basetypes.CallReceiverValues(second.Meta))
}

// TestSelectCallOccurrenceMethod requires an unambiguous owner, position, and method.
func TestSelectCallOccurrenceMethod(t *testing.T) {
	first := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "load"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	second := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "then"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{first, second}}
	position := basetypes.CallFact{Caller: "owner", CallLine: 1, CallCol: 2}
	require.Equal(t, second.To, SelectCallOccurrenceMethod(result, position, "then"))
	require.Empty(t, SelectCallOccurrenceMethod(result, position, "missing"))
	result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, TypeName: "other", Method: "then"}).ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2})
	require.Empty(t, SelectCallOccurrenceMethod(result, position, "then"))
}

// TestSelectCallOccurrenceTargetMatchesNamedNestedCall preserves a bare call inside a chained expression.
func TestSelectCallOccurrenceTargetMatchesNamedNestedCall(t *testing.T) {
	function := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "request", PkgName: "client", IsResolved: true}
	method := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "consume"}
	position := basetypes.CallFact{Caller: "owner", CallLine: 1, CallCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{
		{From: "owner", To: function.ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2},
		{From: "owner", To: method.ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2},
	}}
	fallback := basetypes.ToNode{Name: "request"}
	require.Equal(t, function.ToNodeID(), SelectCallOccurrenceTarget(result, position, fallback).ToNodeID())
	other := function
	other.PkgName = "other"
	result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", To: other.ToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2})
	require.Equal(t, fallback.ToNodeID(), SelectCallOccurrenceTarget(result, position, fallback).ToNodeID())
	position.Caller = "other-owner"
	require.Equal(t, fallback.ToNodeID(), SelectCallOccurrenceTarget(result, position, fallback).ToNodeID())
}
