package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestReceiverRefinementDistinguishesNestedTargets selects only a unique named call at a shared start.
func TestReceiverRefinementDistinguishesNestedTargets(t *testing.T) {
	first := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "First"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	second := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "Second"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{first, second}}
	site := basetypes.CallFact{Caller: "owner", Callee: second.To, CallLine: 1, CallCol: 2}
	require.True(t, RefineCallReceiverValues(result, site, []string{"actual"}))
	require.Equal(t, []string{"actual"}, basetypes.CallReceiverValues(second.Meta))
	require.Empty(t, basetypes.CallReceiverValues(first.Meta))
	result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", To: second.To, Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2})
	require.False(t, RefineCallReceiverValues(result, site, []string{"ambiguous"}))
}

// TestReceiverRefinementUpdatesOnlyMatchingResults retains frozen content across base/full handoff.
func TestReceiverRefinementUpdatesOnlyMatchingResults(t *testing.T) {
	function := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "join"}).InitToNodeID()
	method := (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "join"}).InitToNodeID()
	meta := func(occurrence string) map[string]any {
		return map[string]any{basetypes.MetaCallSiteID: "site", basetypes.MetaOccurrenceID: occurrence, basetypes.MetaCallerCallable: "owner"}
	}
	call := &basetypes.Edge{From: "owner", To: method, Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2, SourceFile: "f.java", Meta: meta("selected")}
	selected := &basetypes.Edge{From: function, To: "result", Kind: basetypes.EdgeReturnsTo, Line: 1, SourceCol: 2, SourceFile: "f.java", Meta: meta("selected")}
	other := &basetypes.Edge{From: function, To: "other", Kind: basetypes.EdgeReturnsTo, Line: 1, SourceCol: 2, SourceFile: "f.java", Meta: meta("nested")}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{call, selected, other}}
	site := basetypes.CallFact{Caller: "owner", Callee: function, CallLine: 1, CallCol: 2, CallSiteID: "site", OccurrenceID: "selected", ReceiverContentValues: []string{"receiver", "read"}}
	require.True(t, RefineCallReceiverValues(result, site, []string{"receiver"}))
	require.Equal(t, []string{"receiver"}, basetypes.CallReceiverValues(selected.Meta))
	require.Equal(t, []string{"receiver", "read"}, basetypes.CallReceiverContentValues(selected.Meta))
	require.Empty(t, basetypes.CallReceiverContentValues(other.Meta))
	call.Meta[basetypes.MetaCallReceiverContentValues].([]string)[0] = "changed"
	require.Equal(t, []string{"receiver", "read"}, basetypes.CallReceiverContentValues(selected.Meta))
}

// TestReceiverRefinementUsesMethodFields distinguishes methods sharing a position.
func TestReceiverRefinementUsesMethodFields(t *testing.T) {
	first := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "load"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	second := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "then"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{first, second}}
	require.True(t, RefineCallReceiverValues(result, basetypes.CallFact{Caller: "owner", Callee: second.To, CallLine: 1, CallCol: 2}, []string{"actual"}))
	require.Empty(t, basetypes.CallReceiverValues(first.Meta))
	require.Equal(t, []string{"actual"}, basetypes.CallReceiverValues(second.Meta))
}

// TestSelectCallOccurrenceMethod requires an unambiguous owner, position, and method.
func TestSelectCallOccurrenceMethod(t *testing.T) {
	first := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "load"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	second := &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "then"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{first, second}}
	position := basetypes.CallFact{Caller: "owner", CallLine: 1, CallCol: 2}
	require.Equal(t, second.To, SelectCallOccurrenceMethod(result, position, "then").ID)
	require.Empty(t, SelectCallOccurrenceMethod(result, position, "missing"))
	result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", To: (basetypes.ToNode{NodeKind: basetypes.KindMethod, TypeName: "other", Method: "then"}).InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2})
	require.Empty(t, SelectCallOccurrenceMethod(result, position, "then"))
}

// TestNativeCallOccurrenceUsesEndpointFacts covers same-position native methods and virtual targets.
func TestNativeCallOccurrenceUsesEndpointFacts(t *testing.T) {
	resolved := &basetypes.Node{Kind: basetypes.KindMethod, Name: "then", TypeName: "Promise"}
	resolved.ID = resolved.IdentityTarget().NativeNodeID()
	virtual := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "load"}
	virtual.ID = virtual.NativeNodeID()
	result := &basetypes.ExtractionResult{}
	result.AddNode(resolved)
	position := basetypes.CallFact{Caller: "owner", CallLine: 1, CallCol: 2}
	known := &basetypes.Edge{From: position.Caller, To: resolved.ID, Kind: basetypes.EdgeCalls, Line: position.CallLine, SourceCol: position.CallCol}
	pending := &basetypes.Edge{From: position.Caller, Kind: basetypes.EdgeCalls, Line: position.CallLine, SourceCol: position.CallCol}
	pending.SetTarget(virtual)
	require.NoError(t, pending.ValidateUnresolvedTarget())
	result.AddEdge(known)
	result.AddEdge(pending)

	require.Equal(t, resolved.ID, SelectCallOccurrenceMethod(result, position, "then").ID)
	selected := SelectCallOccurrenceTarget(result, position, basetypes.ToNode{Method: "load"})
	require.Equal(t, virtual.ID, selected.ToNodeID())
	call := position
	call.Callee = virtual.ID
	require.True(t, RefineCallReceiverValues(result, call, []string{"receiver"}))
	require.Equal(t, []string{"receiver"}, basetypes.CallReceiverValues(pending.Meta))
	require.Empty(t, basetypes.CallReceiverValues(known.Meta))

	other := &basetypes.Node{Kind: basetypes.KindMethod, Name: "then", TypeName: "Other"}
	other.ID = other.IdentityTarget().NativeNodeID()
	result.AddNode(other)
	result.AddEdge(&basetypes.Edge{From: known.From, To: other.ID, Kind: known.Kind, Line: known.Line, SourceCol: known.SourceCol})
	require.Empty(t, SelectCallOccurrenceMethod(result, position, "then"))

	unknown := position
	unknown.Callee = other.ID
	partial := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{resolved}, Edges: []*basetypes.Edge{known, pending}}
	require.False(t, RefineCallReceiverValues(partial, unknown, []string{"incorrect"}))
	require.Empty(t, basetypes.CallReceiverValues(known.Meta))
}

// TestSelectCallOccurrenceTargetMatchesNamedNestedCall preserves a bare call inside a chained expression.
func TestSelectCallOccurrenceTargetMatchesNamedNestedCall(t *testing.T) {
	function := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "request", PkgName: "client", IsResolved: true}
	method := basetypes.ToNode{NodeKind: basetypes.KindMethod, Method: "consume"}
	position := basetypes.CallFact{Caller: "owner", CallLine: 1, CallCol: 2}
	result := &basetypes.ExtractionResult{Edges: []*basetypes.Edge{
		{From: "owner", To: function.InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2},
		{From: "owner", To: method.InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2},
	}}
	fallback := basetypes.ToNode{Name: "request"}
	require.Equal(t, function.InitToNodeID(), SelectCallOccurrenceTarget(result, position, fallback).InitToNodeID())
	other := function
	other.PkgName = "other"
	result.Edges = append(result.Edges, &basetypes.Edge{From: "owner", To: other.InitToNodeID(), Kind: basetypes.EdgeCalls, Line: 1, SourceCol: 2})
	require.Equal(t, fallback.InitToNodeID(), SelectCallOccurrenceTarget(result, position, fallback).InitToNodeID())
	position.Caller = "other-owner"
	require.Equal(t, fallback.InitToNodeID(), SelectCallOccurrenceTarget(result, position, fallback).InitToNodeID())
}
