package basetypes

import "testing"

func TestEdgeKeySeparatesStructuredTypeSlots(t *testing.T) {
	returns := func(position int) EdgeKey {
		return EdgeKeyOf(&Edge{From: "function", To: "type", Kind: EdgeReturns, Meta: map[string]any{MetaReturnPosition: position}})
	}
	if returns(0) == returns(1) || HashEdgeKey(returns(0)) == HashEdgeKey(returns(1)) {
		t.Fatal("return positions must have distinct identities")
	}
	value := EdgeKeyOf(&Edge{From: "local", To: "type", Kind: EdgeTypeCandidate, Meta: map[string]any{MetaTypeCandidateRole: string(TypeCandidateValue)}})
	receiver := EdgeKeyOf(&Edge{From: "local", To: "type", Kind: EdgeTypeCandidate, Meta: map[string]any{MetaTypeCandidateRole: string(TypeCandidateReceiver)}})
	if value == receiver || HashEdgeKey(value) == HashEdgeKey(receiver) {
		t.Fatal("candidate roles must have distinct identities")
	}
}
