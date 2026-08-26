package basetypes

import "testing"

func TestStampReceiverTypeEvidenceCanonicalizesSources(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   string
	}{
		{ReceiverEvidenceExplicitAnnotation, ReceiverEvidenceExplicit},
		{ReceiverEvidenceTypedBinding, ReceiverEvidenceTyped},
		{ReceiverEvidenceFactoryReturn, ReceiverEvidenceNone},
		{ReceiverEvidenceWeakText, ReceiverEvidenceNone},
		{"", ReceiverEvidenceNone},
	} {
		meta := map[string]any{}
		StampReceiverTypeEvidence(meta, nil, "Client", tc.source)
		if got := meta[MetaReceiverEvidence]; got != tc.want {
			t.Fatalf("source %q: evidence = %v, want %q", tc.source, got, tc.want)
		}
	}
}

func TestStampReceiverTypeEvidenceDemotesKnownInterface(t *testing.T) {
	result := &ExtractionResult{Nodes: []*Node{{Kind: KindInterface, Name: "Runner"}}}
	meta := map[string]any{}
	StampReceiverTypeEvidence(meta, result, "Runner", ReceiverEvidenceTyped)
	if got := meta[MetaReceiverEvidence]; got != ReceiverEvidenceNone {
		t.Fatalf("interface evidence = %v, want none", got)
	}
}

func TestStampReceiverTypeEvidenceDemotesUnsupportedTypes(t *testing.T) {
	for _, receiverType := range []string{"interface{}", "Runner|Worker", "func()"} {
		meta := map[string]any{}
		StampReceiverTypeEvidence(meta, nil, receiverType, ReceiverEvidenceTyped)
		if got := meta[MetaReceiverEvidence]; got != ReceiverEvidenceNone {
			t.Fatalf("type %q evidence = %v, want none", receiverType, got)
		}
	}
}
