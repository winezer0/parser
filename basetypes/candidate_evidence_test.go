package basetypes

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestNormalizeCandidateEvidence verifies semantic support merging and stable ordering.
func TestNormalizeCandidateEvidence(t *testing.T) {
	first := CandidateSupport{Origin: OriginASTInferredFallback, MatchType: CandidateMatchReceiverType, ResolutionEvidence: EvidenceReceiverType, Reason: ResolverReasonTypedReceiver}
	second := CandidateSupport{Origin: OriginTextMatched, MatchType: CandidateMatchName, ResolutionEvidence: EvidenceHeuristic, Reason: ResolverReasonAmbiguousFallback}
	values, err := NormalizeCandidateEvidence([]CandidateEvidence{
		{CandidateID: "b", Supports: []CandidateSupport{second}},
		{CandidateID: "a", Supports: []CandidateSupport{first}},
		{CandidateID: "a", Supports: []CandidateSupport{{Origin: first.Origin, MatchType: first.MatchType, ResolutionEvidence: EvidenceReceiverType | EvidenceTypeInference, Reason: first.Reason}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 || values[1].CandidateID != "a" || len(values[1].Supports) != 1 || values[1].Supports[0].ResolutionEvidence != EvidenceReceiverType|EvidenceTypeInference {
		t.Fatalf("normalized evidence = %#v", values)
	}
}

func TestDecodeResolutionSupports(t *testing.T) {
	values, err := DecodeResolutionSupports([]any{map[string]any{
		"origin": OriginTextMatched, "match_type": CandidateMatchName,
		"resolution_evidence": float64(EvidenceHeuristic), "reason": "unique name",
	}})
	if err != nil || len(values) != 1 || values[0].MatchType != CandidateMatchName || values[0].Origin != OriginTextMatched {
		t.Fatalf("resolution supports = %#v, err = %v", values, err)
	}
}

// TestCandidateEvidenceJSONRoundTrip verifies the canonical persisted shape.
func TestCandidateEvidenceJSONRoundTrip(t *testing.T) {
	want := []CandidateEvidence{{CandidateID: "target", Supports: []CandidateSupport{{Origin: OriginTextMatched, MatchType: CandidateMatchName, ResolutionEvidence: EvidenceHeuristic, Reason: ResolverReasonAmbiguousFallback}}}}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var shaped []any
	if err := json.Unmarshal(raw, &shaped); err != nil {
		t.Fatal(err)
	}
	got, err := DecodeCandidateEvidence(shaped)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %#v, want %#v", got, want)
	}
}

func TestHasCandidateEvidence(t *testing.T) {
	tests := []struct {
		name string
		edge *Edge
		want bool
	}{
		{name: "nil edge"},
		{name: "empty metadata", edge: &Edge{Meta: map[string]any{}}},
		{name: "candidate count", edge: &Edge{Meta: map[string]any{MetaCandidateCount: 1}}, want: true},
		{name: "zero candidate count", edge: &Edge{Meta: map[string]any{MetaCandidateCount: int64(0)}}},
		{name: "decoded candidate", edge: &Edge{Meta: map[string]any{MetaCandidateEvidence: []CandidateEvidence{{CandidateID: "target", Supports: []CandidateSupport{{MatchType: CandidateMatchName, Reason: "same name"}}}}}}, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := HasCandidateEvidence(test.edge); got != test.want {
				t.Fatalf("HasCandidateEvidence() = %v, want %v", got, test.want)
			}
		})
	}
}

// TestCandidateEvidencePurpose distinguishes target selection from audit branches.
func TestCandidateEvidencePurpose(t *testing.T) {
	selection := &Edge{Meta: map[string]any{MetaCandidateEvidence: []CandidateEvidence{{CandidateID: "target", Supports: []CandidateSupport{{MatchType: CandidateMatchName, Reason: "name"}}}}}}
	audit := &Edge{Meta: map[string]any{MetaCandidateEvidence: []CandidateEvidence{{CandidateID: "target", Supports: []CandidateSupport{{MatchType: CandidateMatchDynamicDispatch, ResolutionEvidence: EvidenceHeuristic, Reason: ResolverReasonSpeculativeDispatch}}}}}}
	mixedDynamic := &Edge{Kind: EdgeCalls, Meta: map[string]any{
		MetaResolverReason: ResolverReasonSpeculativeDispatch,
		MetaCandidateEvidence: []CandidateEvidence{{CandidateID: "target", Supports: []CandidateSupport{
			{MatchType: CandidateMatchDynamicDispatch, ResolutionEvidence: EvidenceHeuristic, Reason: ResolverReasonSpeculativeDispatch},
			{MatchType: CandidateMatchReceiverType, ResolutionEvidence: EvidenceReceiverType, Reason: ResolverReasonTypedReceiver},
		}}},
	}}
	truncatedDynamic := &Edge{Kind: EdgeCalls, Meta: map[string]any{
		MetaCandidateEvidence:  []CandidateEvidence{{CandidateID: "target", Supports: []CandidateSupport{{MatchType: CandidateMatchDynamicDispatch, ResolutionEvidence: EvidenceHeuristic, Reason: ResolverReasonSpeculativeDispatch}}}},
		MetaCandidateTruncated: true,
	}}
	truncatedWithoutEvidence := &Edge{Meta: map[string]any{MetaCandidateTruncated: true}}
	legacyDynamic := &Edge{Kind: EdgeCalls, Meta: map[string]any{
		MetaCandidateCount: 1,
		MetaResolverReason: ResolverReasonSpeculativeDispatch,
	}}
	malformedEvidence := &Edge{Kind: EdgeCalls, Meta: map[string]any{
		MetaCandidateEvidence: "not-structured-evidence",
		MetaDynamicMechanism:  "interface_dispatch",
	}}
	if !HasTargetSelectionCandidateEvidence(selection) || HasAuditCandidateEvidence(selection) {
		t.Fatalf("selection candidate classification is invalid")
	}
	if HasTargetSelectionCandidateEvidence(audit) || !HasAuditCandidateEvidence(audit) {
		t.Fatalf("audit candidate classification is invalid")
	}
	if !HasTargetSelectionCandidateEvidence(mixedDynamic) || HasAuditCandidateEvidence(mixedDynamic) {
		t.Fatalf("mixed dynamic and static evidence must remain target-selection evidence")
	}
	if !HasTargetSelectionCandidateEvidence(truncatedDynamic) || HasAuditCandidateEvidence(truncatedDynamic) {
		t.Fatalf("truncated evidence must remain conservatively target-selection evidence")
	}
	if !HasTargetSelectionCandidateEvidence(truncatedWithoutEvidence) || HasAuditCandidateEvidence(truncatedWithoutEvidence) {
		t.Fatalf("truncated missing evidence must remain conservatively target-selection evidence")
	}
	if !HasTargetSelectionCandidateEvidence(legacyDynamic) || HasAuditCandidateEvidence(legacyDynamic) {
		t.Fatalf("legacy dynamic metadata must use conservative fallback")
	}
	if !HasTargetSelectionCandidateEvidence(malformedEvidence) || HasAuditCandidateEvidence(malformedEvidence) {
		t.Fatalf("malformed structured evidence must use conservative fallback")
	}
}

// TestClearCandidateEvidence preserves non-candidate metadata while clearing provisional state.
func TestClearCandidateEvidence(t *testing.T) {
	edge := &Edge{Meta: map[string]any{
		MetaCandidateCount: 1, MetaCandidateEvidence: []CandidateEvidence{{CandidateID: "target"}},
		MetaCandidateSource: "test", MetaCandidateTotal: 2, MetaSemanticSource: "provider",
	}}
	ClearCandidateEvidence(edge)
	if HasCandidateEvidence(edge) {
		t.Fatal("candidate evidence was not cleared")
	}
	if edge.Meta[MetaSemanticSource] != "provider" {
		t.Fatal("non-candidate metadata was removed")
	}
}

// TestValidateCandidateSupportRejectsInvalidCombinations verifies writer-boundary validation.
func TestValidateCandidateSupportRejectsInvalidCombinations(t *testing.T) {
	tests := []CandidateSupport{
		{MatchType: CandidateMatchFinalGuard, Reason: ResolverReasonResolvedTarget},
		{MatchType: CandidateMatchReceiverType, Reason: ResolverReasonTypedReceiver},
		{MatchType: CandidateMatchImportPath, Reason: ResolverReasonImportAlias, ImportPath: "pkg"},
		{MatchType: CandidateMatchDynamicDispatch, Reason: ResolverReasonSpeculativeDispatch},
	}
	for _, support := range tests {
		if err := ValidateCandidateSupport(support); err == nil {
			t.Fatalf("support %#v unexpectedly valid", support)
		}
	}
}
