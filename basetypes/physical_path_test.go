package basetypes

import "testing"

func TestNormalizePhysicalPath(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "windows relative", in: `..\testdata\main.go`, want: "../testdata/main.go"},
		{name: "windows absolute", in: `C:\repo\main.go`, want: "C:/repo/main.go"},
		{name: "already normalized", in: "src/main.go", want: "src/main.go"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizePhysicalPath(tc.in); got != tc.want {
				t.Fatalf("NormalizePhysicalPath(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
