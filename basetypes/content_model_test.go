package basetypes

import "testing"

// TestIndependentReturnRequiresCompleteEvidence prevents malformed model metadata from suppressing conservative dependencies.
func TestIndependentReturnRequiresCompleteEvidence(t *testing.T) {
	for _, removed := range []string{"", MetaIndependentReturn, MetaReturnsToCall, MetaContentModel, MetaContentModelVersion, MetaCallSiteID, MetaOccurrenceID, MetaReturnPosition} {
		edge := &Edge{Kind: EdgeReturnsTo, Meta: map[string]any{MetaIndependentReturn: true, MetaReturnsToCall: true, MetaContentModel: "go.http.content", MetaContentModelVersion: float64(1), MetaCallSiteID: "site", MetaOccurrenceID: "occurrence", MetaReturnPosition: float64(0)}}
		if removed != "" {
			delete(edge.Meta, removed)
		}
		if got := HasIndependentContentReturn(edge); got != (removed == "") {
			t.Fatalf("removed=%q admitted=%v", removed, got)
		}
	}
	if HasIndependentContentReturn(nil) || HasIndependentContentReturn(&Edge{}) {
		t.Fatal("missing return admitted")
	}
}
