package basetypes

import (
	"testing"
)

func TestOriginScore_Speculative(t *testing.T) {
	if OriginScore(OriginSpeculative) >= OriginScore(OriginTextMatched) {
		t.Errorf("speculative (%v) must score below text_matched (%v)",
			OriginScore(OriginSpeculative), OriginScore(OriginTextMatched))
	}
	if OriginScore(OriginSpeculative) <= OriginScore(OriginUnknown) {
		t.Errorf("speculative must score above unknown")
	}
	if MeetsMinTier(OriginSpeculative, OriginTextMatched) {
		t.Errorf("min_tier=text_matched must exclude speculative edges")
	}
	if !MeetsMinTier(OriginSpeculative, "") {
		t.Errorf("empty min_tier must pass speculative edges")
	}
}

func TestEdge_IsSpeculative(t *testing.T) {
	if (&Edge{}).IsSpeculative() {
		t.Errorf("plain edge must not be speculative")
	}
	e := &Edge{Meta: map[string]any{MetaSpeculative: true}}
	if !e.IsSpeculative() {
		t.Errorf("edge with MetaSpeculative=true must be speculative")
	}
}
