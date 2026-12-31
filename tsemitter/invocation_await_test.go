package tsemitter

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestNativeInvocationSourceRoundTrip carries the provisional endpoint across process serialization.
func TestNativeInvocationSourceRoundTrip(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	emitter := NewNodeEmitter(NodeEmitterConfig{FilePath: "test.py", Language: basetypes.LanguagePython, Result: result})
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "load", Language: emitter.Language}
	callee.ID = callee.NativeNodeID()
	calleeID := emitter.ToNodeID(callee)
	require.Equal(t, callee.ID, calleeID)

	const site = "read-site"
	const occurrence = site + "\x00span:5:12"
	receiver := &basetypes.Node{Kind: basetypes.KindFunction, Name: callee.Name, Language: emitter.Language, FilePath: "provider.py", StartLine: 2}
	receiver.ID = receiver.IdentityTarget().NativeNodeID()
	result.AddNode(receiver)
	call := emitter.Edge(EdgeSpec{From: "owner", To: receiver.IdentityTarget(), Kind: basetypes.EdgeCalls, Line: 3, SourceCol: 4,
		Meta: map[string]any{basetypes.MetaCallSiteID: site, basetypes.MetaOccurrenceID: occurrence, basetypes.MetaCallResultAwaited: true}})
	binding := emitter.Edge(EdgeSpec{From: calleeID, To: basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "value", IsResolved: true}, Kind: basetypes.EdgeReturnsTo, Line: 3, SourceCol: 4,
		Meta: map[string]any{basetypes.MetaCallerCallable: "owner", basetypes.MetaCalleeTarget: calleeID, basetypes.MetaCallSiteID: site}})
	result.AddEdge(binding)
	result.AddEdge(call)
	emitter.NormalizeInvocationBindingOccurrences()
	emitter.NormalizeInvocationAwaitFacts()
	require.Equal(t, occurrence, binding.Meta[basetypes.MetaOccurrenceID])
	require.Equal(t, true, binding.Meta[basetypes.MetaCallResultAwaited])

	data, err := json.Marshal(binding)
	require.NoError(t, err)
	var reopened basetypes.Edge
	require.NoError(t, json.Unmarshal(data, &reopened))
	source, unresolved := reopened.UnresolvedSourceInfo()
	require.True(t, unresolved)
	require.Equal(t, callee, source)
}

// TestInvocationAwaitFactsRequiresExactEvidence preserves same-line occurrence and target separation.
func TestInvocationAwaitFactsRequiresExactEvidence(t *testing.T) {
	(*NodeEmitter)(nil).NormalizeInvocationAwaitFacts()
	(&NodeEmitter{}).NormalizeInvocationAwaitFacts()
	for _, test := range []struct {
		name   string
		mutate func(*basetypes.Edge)
		want   bool
	}{
		{"exact", func(*basetypes.Edge) {}, true},
		{"different-site", func(e *basetypes.Edge) { e.Meta[basetypes.MetaCallSiteID] = "other" }, false},
		{"different-occurrence", func(e *basetypes.Edge) { e.Meta[basetypes.MetaOccurrenceID] = "other" }, false},
		{"different-column", func(e *basetypes.Edge) { e.SourceCol++ }, false},
		{"different-target", func(e *basetypes.Edge) {
			e.To = (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "other", IsResolved: true}).ToNodeID()
		}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			caller := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "caller", IsResolved: true}).ToNodeID()
			target := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "callee", IsResolved: true}).ToNodeID()
			meta := map[string]any{basetypes.MetaCallSiteID: "site", basetypes.MetaOccurrenceID: "occurrence", basetypes.MetaCallResultAwaited: true}
			call := &basetypes.Edge{Kind: basetypes.EdgeCalls, From: caller, To: target, SourceFile: "test.py", Line: 2, SourceCol: 3, Meta: meta}
			binding := *call
			binding.Kind = basetypes.EdgeArgOf
			binding.Meta = maps.Clone(meta)
			delete(binding.Meta, basetypes.MetaCallResultAwaited)
			binding.Meta[basetypes.MetaCallerCallable] = caller
			test.mutate(&binding)
			em := &NodeEmitter{Result: &basetypes.ExtractionResult{Edges: []*basetypes.Edge{call, &binding}}}
			em.NormalizeInvocationAwaitFacts()
			require.Equal(t, test.want, binding.Meta[basetypes.MetaCallResultAwaited] == true)
			require.Equal(t, basetypes.EdgeArgOf, binding.Kind)
		})
	}
}
