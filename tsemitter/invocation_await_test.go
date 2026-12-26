package tsemitter

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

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
