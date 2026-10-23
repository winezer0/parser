package typescript

import (
	"strings"
	"testing"
)

// TestTSTypeReferenceNormalizationContracts checks wrappers and composite boundaries.
func TestTSTypeReferenceNormalizationContracts(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{": readonly Promise<ReadonlyArray<User[]>>", "User"},
		{"((User))", "User"},
		{"Awaited<Array<User>>", "User"},
		{"", ""},
	} {
		if got := canonicalizeTSTypeRef(tc.raw); got != tc.want {
			t.Errorf("canonicalize %q=%q, want %q", tc.raw, got, tc.want)
		}
	}
	for _, tc := range []struct {
		raw  string
		want []string
	}{
		{": Promise<Map<string | number, Box<User>>> | null", []string{"Promise<Map<string | number, Box<User>>>", "null"}},
		{"(A | B) & C", []string{"(A | B)", "C"}},
		{"", nil},
	} {
		got := splitTSUnionType(tc.raw)
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("split %q=%v, want %v", tc.raw, got, tc.want)
		}
	}
	if got := splitTSUnionType(strings.Repeat("T | ", maxTSUnionMembers+1) + "T"); got != nil {
		t.Fatalf("oversized union must remain conservative: %v", got)
	}
}
