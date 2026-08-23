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
