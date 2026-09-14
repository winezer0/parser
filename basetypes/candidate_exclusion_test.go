package basetypes

import "testing"

func TestCandidateExclusionsRoundTripShape(t *testing.T) {
	values, err := DecodeCandidateExclusions([]any{map[string]any{
		"candidate_id": "target", "resolution_evidence": float64(EvidenceReceiverType),
		"reason": CandidateExclusionReceiverTypeConflict, "detail": "A != B",
	}})
	if err != nil || len(values) != 1 || values[0].Reason != CandidateExclusionReceiverTypeConflict {
		t.Fatalf("candidate exclusions = %#v, err = %v", values, err)
	}
}
