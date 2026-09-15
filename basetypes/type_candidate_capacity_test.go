package basetypes

import "testing"

func TestValidateTypeCandidateCapacityFact(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fact TypeCandidateCapacityFact
		ok   bool
	}{
		{name: "within limit", fact: TypeCandidateCapacityFact{Provider: "lsp", Role: TypeCandidateValue, OriginalCount: 8, RetainedCount: 8}, ok: true},
		{name: "overflow", fact: TypeCandidateCapacityFact{Provider: "lsp", Role: TypeCandidateReturn, ReturnPosition: 1, OriginalCount: 10, RetainedCount: 8, Overflowed: true}, ok: true},
		{name: "missing provider", fact: TypeCandidateCapacityFact{Role: TypeCandidateValue}, ok: false},
		{name: "unknown role", fact: TypeCandidateCapacityFact{Provider: "lsp", Role: "unknown"}, ok: false},
		{name: "invalid non-return position", fact: TypeCandidateCapacityFact{Provider: "lsp", Role: TypeCandidateValue, ReturnPosition: 1, OriginalCount: 1, RetainedCount: 1}, ok: false},
		{name: "retained above limit", fact: TypeCandidateCapacityFact{Provider: "lsp", Role: TypeCandidateValue, OriginalCount: 9, RetainedCount: 9}, ok: false},
		{name: "inconsistent overflow", fact: TypeCandidateCapacityFact{Provider: "lsp", Role: TypeCandidateValue, OriginalCount: 9, RetainedCount: 8}, ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateTypeCandidateCapacityFact(test.fact)
			if (err == nil) != test.ok {
				t.Fatalf("ValidateTypeCandidateCapacityFact() error = %v, want valid %v", err, test.ok)
			}
		})
	}
}
