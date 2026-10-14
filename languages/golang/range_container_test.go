package golang

import "testing"

// TestGoRangeNestedKeyTypes preserves complete array and generic map keys.
func TestGoRangeNestedKeyTypes(t *testing.T) {
	for _, tc := range []struct {
		container string
		slot      int
		want      string
	}{
		{"map[[2]int]*Item", 0, "[2]int"},
		{"map[[2]int]*Item", 1, "*Item"},
		{"map[Key[string]][]Item", 0, "Key[string]"},
		{"map[Key[string]][]Item", 1, "[]Item"},
		{"map[[2]int", 1, ""},
		{"map[string]Item", 2, ""},
		{"[4]*Item", 1, "*Item"},
		{"[4]*Item", 0, ""},
	} {
		t.Run(tc.container+string(rune('0'+tc.slot)), func(t *testing.T) {
			if got := goRangeResultType(tc.container, tc.slot); got != tc.want {
				t.Fatalf("type=%q, want %q", got, tc.want)
			}
		})
	}
}
