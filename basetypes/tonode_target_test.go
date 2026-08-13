package basetypes

import "testing"

func TestToNodeFromIDPreservesCanonicalState(t *testing.T) {
	cases := []struct {
		name     string
		id       string
		resolved bool
	}{
		{
			name:     "resolved target",
			id:       "NODE::[local]::[value]::[main.go]::[4]::[8]::[Language:go]",
			resolved: true,
		},
		{
			name:     "unresolved target",
			id:       "UNRS::[function]::[helper]::[]::[-1]::[-1]::[Language:go]",
			resolved: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ToNodeFromID(tc.id)
			if got.ID != tc.id {
				t.Fatalf("ID = %q, want %q", got.ID, tc.id)
			}
			if got.IsResolved != tc.resolved {
				t.Fatalf("IsResolved = %v, want %v", got.IsResolved, tc.resolved)
			}
			if got.ToNodeID() != tc.id {
				t.Fatalf("round-trip ID = %q, want %q", got.ToNodeID(), tc.id)
			}
		})
	}
}

func TestToNodeFromIDNormalizesOpaqueTarget(t *testing.T) {
	got := ToNodeFromID("legacy:value")
	want := (ToNode{ID: "legacy:value", IsResolved: true}).ToNodeID()
	if !got.IsResolved || got.ToNodeID() != want {
		t.Fatalf("opaque target was not normalized: got=%#v want=%q", got, want)
	}
}

func TestMakeEdgeUsesTargetResolutionState(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		origin string
	}{
		{
			name:   "resolved target",
			id:     "NODE::[local]::[value]::[main.go]::[4]::[8]::[Language:go]",
			origin: OriginASTResolved,
		},
		{
			name:   "unresolved target",
			id:     "UNRS::[function]::[helper]::[]::[-1]::[-1]::[Language:go]",
			origin: OriginASTInferred,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			edge := MakeEdge("source", ToNodeFromID(tc.id), EdgeValueFlow, "main.go", 4)
			if edge.To != tc.id || edge.Origin != tc.origin {
				t.Fatalf("edge = %#v, want target=%q origin=%q", edge, tc.id, tc.origin)
			}
		})
	}
}
