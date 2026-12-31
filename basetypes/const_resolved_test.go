package basetypes

import "testing"

func TestCanonicalTargetState(t *testing.T) {
	resolvedID := ToNode{
		NodeKind:   KindFunction,
		Name:       "Run",
		FilePath:   "main.go",
		StartLine:  1,
		StartCol:   1,
		IsResolved: true,
	}.InitToNodeID()
	unresolvedID := ToNode{
		NodeKind:   KindFunction,
		Name:       "Run",
		IsResolved: false,
	}.InitToNodeID()

	cases := []struct {
		name           string
		id             string
		wantResolved   bool
		wantUnresolved bool
	}{
		{name: "resolved canonical ID", id: resolvedID, wantResolved: true},
		{name: "unresolved canonical ID", id: unresolvedID, wantUnresolved: true},
		{name: "legacy bare unresolved ID", id: "UNRS::Run"},
		{name: "malformed canonical prefix", id: "NODE::broken"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsResolvedTarget(tc.id); got != tc.wantResolved {
				t.Fatalf("IsResolvedTarget(%q) = %t, want %t", tc.id, got, tc.wantResolved)
			}
			if got := IsCanonicalUnresolvedTarget(tc.id); got != tc.wantUnresolved {
				t.Fatalf("IsCanonicalUnresolvedTarget(%q) = %t, want %t", tc.id, got, tc.wantUnresolved)
			}
		})
	}
}
