package basetypes

import (
	"reflect"
	"strings"
	"testing"
)

// legacyBracketSplit retains the previous scanning contract as a differential oracle.
func legacyBracketSplit(s string, n int) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s)-1 && (n <= 0 || len(parts) < n-1); i++ {
		if s[i] == '[' {
			depth++
		} else if s[i] == ']' {
			if depth > 0 {
				depth--
			}
		} else if s[i] == ':' && s[i+1] == ':' && depth == 0 {
			parts = append(parts, s[start:i])
			i++
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// FuzzBracketSplitMatchesLegacy covers malformed delimiters and all split limits.
func FuzzBracketSplitMatchesLegacy(f *testing.F) {
	for _, s := range []string{"", "a", "::", "[a::[b]]::[]::x", "[unclosed::x", "]::[", "%5B::%25", strings.Repeat("[]::", 100), strings.Repeat("x", 8192)} {
		f.Add(s, 0)
		f.Add(s, 1)
		f.Add(s, 3)
		f.Add(s, -1)
	}
	f.Fuzz(func(t *testing.T, s string, n int) {
		if got, want := splitBracketAware(s, n), legacyBracketSplit(s, n); !reflect.DeepEqual(got, want) {
			t.Fatalf("split %q limit %d: got %#v, want %#v", s, n, got, want)
		}
	})
}

// BenchmarkBracketSplit measures allocation for representative field shapes.
func BenchmarkBracketSplit(b *testing.B) {
	for _, tc := range []struct{ name, input string }{
		{"small", "[function]::[run]::[a.go]::[1]::[1]"},
		{"optional", "[method]::[Run]::[src/a.go]::[12]::[3]::[QualName:pkg.Type.Run]::[PkgName:pkg]::[ScopeID:scope]::[TypeName:Type]::[Language:go]"},
		{"nested", "[local]::[value]::[a.go]::[1]::[1]::[QualName:[owner::[nested]]]::[Language:go]"},
		{"long", strings.Repeat("[field]::", 100) + "[]"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = splitBracketAware(tc.input, 0)
			}
		})
	}
}
