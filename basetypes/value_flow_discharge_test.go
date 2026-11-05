package basetypes

import (
	"encoding/json"
	"testing"
)

// TestDischargeOriginalOperation preserves other same-code diagnostics across JSON persistence.
func TestDischargeOriginalOperation(t *testing.T) {
	first := StageDiagnostic{Code: GapOpaqueValueFlow, FilePath: "a.go", Symbol: "owner", NodeID: "read", Line: 3, Column: 5, Count: 1}
	second := first
	second.Line = 4
	node := &Node{Meta: map[string]any{}}
	for _, diagnostic := range []StageDiagnostic{first, second} {
		if err := AddValueFlowDiagnostic(node, diagnostic); err != nil {
			t.Fatal(err)
		}
	}
	encoded, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, node); err != nil {
		t.Fatal(err)
	}
	first.Count = 99
	if changed, err := RemoveValueFlowDiagnostic(node, first); err != nil || !changed {
		t.Fatalf("changed=%v error=%v", changed, err)
	}
	remaining, err := ValueFlowDiagnostics(node)
	if err != nil || len(remaining) != 1 || remaining[0].Line != 4 || len(ValueFlowGapCodes(node)) != 1 {
		t.Fatalf("remaining=%v error=%v", remaining, err)
	}
	if changed, err := RemoveValueFlowDiagnostic(node, first); err != nil || changed {
		t.Fatalf("duplicate changed=%v error=%v", changed, err)
	}
	if changed, err := RemoveValueFlowDiagnostic(node, second); err != nil || !changed || len(ValueFlowGapCodes(node)) != 0 {
		t.Fatalf("last changed=%v error=%v", changed, err)
	}
	if changed, err := RemoveValueFlowDiagnostic(nil, first); err != nil || changed {
		t.Fatalf("nil changed=%v error=%v", changed, err)
	}
}
