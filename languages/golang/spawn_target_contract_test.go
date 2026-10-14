package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoSpawnTargetEvidence rejects ambiguous methods and respects pointer receiver equivalence.
func TestGoSpawnTargetEvidence(t *testing.T) {
	methods := []*basetypes.Node{
		{ID: "method-a", Kind: basetypes.KindMethod, Name: "Run", TypeName: "A"},
		{ID: "method-b", Kind: basetypes.KindMethod, Name: "Run", TypeName: "B"},
		{ID: "function", Kind: basetypes.KindFunction, Name: "Launch"},
	}
	for _, tc := range []struct {
		name     string
		call     goDeferredCall
		env      typeEnv
		wantID   string
		wantKind basetypes.NodeKind
		wantName string
	}{
		{"function", goDeferredCall{callName: "Launch"}, nil, "function", "", ""},
		{"missing function", goDeferredCall{callName: "Unknown"}, nil, "", basetypes.KindFunction, "Unknown"},
		{"pointer receiver", goDeferredCall{isSelector: true, receiver: "value", method: "Run"}, typeEnv{"value": "*A"}, "method-a", "", ""},
		{"unknown type", goDeferredCall{isSelector: true, receiver: "Unknown", method: "Run"}, nil, "", basetypes.KindMethod, "Run"},
		{"ambiguous", goDeferredCall{isSelector: true, method: "Run"}, nil, "", basetypes.KindMethod, "Run"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{Nodes: methods}
			got := (&GoHandler{}).resolveSpawnTarget(tc.call, result, tc.env)
			if got.ID != tc.wantID || got.NodeKind != tc.wantKind {
				t.Fatalf("target=%#v", got)
			}
			if tc.wantID != "" && !got.IsResolved {
				t.Fatalf("resolved target lost: %#v", got)
			}
			if tc.wantID == "" && (got.IsResolved || (got.Name != tc.wantName && got.Method != tc.wantName)) {
				t.Fatalf("fallback=%#v", got)
			}
		})
	}
}
