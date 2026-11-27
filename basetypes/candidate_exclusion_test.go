package basetypes

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCandidateExclusionsRoundTripShape(t *testing.T) {
	values, err := DecodeCandidateExclusions([]any{map[string]any{
		"candidate_id": "target", "resolution_evidence": float64(EvidenceReceiverType),
		"reason": CandidateExclusionReceiverTypeConflict, "detail": "A != B",
	}})
	if err != nil || len(values) != 1 || values[0].Reason != CandidateExclusionReceiverTypeConflict {
		t.Fatalf("candidate exclusions = %#v, err = %v", values, err)
	}
}

// TestCandidateExclusionsUseNumberRoundTrip preserves exclusion flags through JSON metadata.
func TestCandidateExclusionsUseNumberRoundTrip(t *testing.T) {
	want := []CandidateExclusion{{
		CandidateID: "target", Evidence: EvidenceExplicitImport | EvidenceModuleBinding,
		Reason: CandidateExclusionReceiverTypeConflict, Detail: "A != B",
	}}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var shaped []any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&shaped); err != nil {
		t.Fatal(err)
	}
	got, err := DecodeCandidateExclusions(shaped)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UseNumber round trip = %#v, want %#v", got, want)
	}
}
