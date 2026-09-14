package closure

import "testing"

func TestMakeClosureName(t *testing.T) {
	for _, test := range []struct {
		line int
		want string
	}{
		{line: 0, want: "closure@0"},
		{line: 12, want: "closure@12"},
		{line: -1, want: "closure@-1"},
	} {
		if got := MakeClosureName(test.line); got != test.want {
			t.Fatalf("MakeClosureName(%d) = %q, want %q", test.line, got, test.want)
		}
	}
}
