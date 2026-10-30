package basetypes

import "testing"

// TestCallReceiverFactRoundTrip retains the convention when a pending fact is materialized.
func TestCallReceiverFactRoundTrip(t *testing.T) {
	for _, mode := range []string{CallReceiverBound, CallReceiverExplicit} {
		t.Run(mode, func(t *testing.T) {
			edge := &Edge{Kind: EdgeArgOf, Meta: map[string]any{MetaCallReceiverMode: mode}}
			fact := DataflowFactFromEdge(edge)
			if fact.CallReceiverMode != mode || fact.ToEdge("caller").Meta[MetaCallReceiverMode] != mode {
				t.Fatal("receiver convention lost")
			}
		})
	}
}
