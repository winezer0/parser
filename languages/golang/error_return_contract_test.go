package golang

import "testing"

// TestGoErrorReturnTypes distinguishes named results and nested type commas.
func TestGoErrorReturnTypes(t *testing.T) {
	for _, tc := range []struct{ result, want string }{
		{"error", "error"},
		{"(value string, err error)", "error"},
		{"(value string, err *pkg.ReadError)", "ReadError"},
		{"(err *pkg.FailureErr)", "FailureErr"},
		{"(f func(int, string), err error)", "error"},
		{"(value pkg.Container[int, string])", ""},
		{"(value string)", ""},
		{"[]ReadError", ""},
		{"map[string]ReadError", ""},
		{"*pkg.ReadError[int]", "ReadError"},
		{"*pkg.ReadError[int, string]", "ReadError"},
		{"", ""},
		{"(value string,)", ""},
	} {
		t.Run(tc.result, func(t *testing.T) {
			if got := parseLastReturnTypeForError(tc.result); got != tc.want {
				t.Fatalf("error type=%q, want %q", got, tc.want)
			}
		})
	}
}
