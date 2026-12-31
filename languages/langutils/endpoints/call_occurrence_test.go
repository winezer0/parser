package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCallOccurrenceTarget verifies exact ownership, source position and ambiguity handling.
func TestCallOccurrenceTarget(t *testing.T) {
	call := basetypes.CallFact{Caller: "owner", CallLine: 3, CallCol: 5}
	target := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "target", IsResolved: true}).InitToNodeID()
	other := (basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "other", IsResolved: true}).InitToNodeID()
	for _, test := range []struct {
		name   string
		result *basetypes.ExtractionResult
		want   string
	}{
		{name: "nil"},
		{name: "exact", result: &basetypes.ExtractionResult{Edges: []*basetypes.Edge{
			nil,
			{Kind: basetypes.EdgeCalls, From: "other", To: other, Line: 3, SourceCol: 5},
			{Kind: basetypes.EdgeCalls, From: "owner", To: other, Line: 3, SourceCol: 6},
			{Kind: basetypes.EdgeCalls, From: "owner", To: target, Line: 3, SourceCol: 5},
		}}, want: target},
		{name: "ambiguous", result: &basetypes.ExtractionResult{Edges: []*basetypes.Edge{
			{Kind: basetypes.EdgeCalls, From: "owner", To: target, Line: 3, SourceCol: 5},
			{Kind: basetypes.EdgeCalls, From: "owner", To: other, Line: 3, SourceCol: 5},
		}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := selectCallOccurrence(test.result, call, "").ID; got != test.want {
				t.Fatalf("target = %q, want %q", got, test.want)
			}
		})
	}
}
