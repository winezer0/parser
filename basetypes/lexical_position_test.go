package basetypes

import "testing"

// TestLexicalPositionIdentity checks public source identity encoding.
func TestLexicalPositionIdentity(t *testing.T) {
	for _, test := range []struct {
		position LexicalPosition
		want     string
	}{
		{LexicalPosition{Line: 2, Column: 3}, "2:3"},
		{LexicalPosition{Line: 0, Column: 3}, ""},
		{LexicalPosition{Line: 2, Column: 0}, ""},
	} {
		if got := test.position.Identity(); got != test.want {
			t.Fatalf("Identity()=%q want %q", got, test.want)
		}
	}
}
