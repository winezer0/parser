package golang

import (
	"strings"
	"testing"
)

// TestExtractDocAbove covers supported comment forms and documentation boundaries.
func TestExtractDocAbove(t *testing.T) {
	long := strings.Repeat("x", 501)
	cases := []struct {
		name      string
		source    string
		startRow0 int
		lang      docCommentLang
		want      string
	}{
		{"slash", "// first\n// second\nfunc f() {}", 2, DocLangSlashSlash, "first\nsecond"},
		{"slash_stops_at_blank", "// first\n\nfunc f() {}", 2, DocLangSlashSlash, ""},
		{"slash_stops_at_code", "x := 1\n// second\nfunc f() {}", 2, DocLangSlashSlash, ""},
		{"block", "/* first\n * second\n */\nfunc f() {}", 3, DocLangBlockStar, "first\nsecond"},
		{"block_rejects_inline_close", "/* first */\nfunc f() {}", 1, DocLangBlockStar, ""},
		{"truncates", "// " + long + "\nfunc f() {}", 1, DocLangSlashSlash, strings.Repeat("x", 500)},
		{"invalid_row", "// first", 0, DocLangSlashSlash, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ExtractDocAbove([]byte(tc.source), tc.startRow0, tc.lang); got != tc.want {
				t.Fatalf("ExtractDocAbove() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestGoVisibilityHelpers checks both visibility naming conventions.
func TestGoVisibilityHelpers(t *testing.T) {
	cases := []struct {
		name           string
		caseWant       string
		underscoreWant string
	}{
		{"", VisibilityPrivate, VisibilityPublic},
		{"Exported", VisibilityPublic, VisibilityPublic},
		{"private", VisibilityPrivate, VisibilityPublic},
		{"_private", VisibilityPrivate, VisibilityPrivate},
		{"regular", VisibilityPrivate, VisibilityPublic},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := VisibilityByCase(tc.name); got != tc.caseWant {
				t.Fatalf("VisibilityByCase(%q) = %q, want %q", tc.name, got, tc.caseWant)
			}
			if got := VisibilityByUnderscore(tc.name); got != tc.underscoreWant {
				t.Fatalf("VisibilityByUnderscore(%q) = %q, want %q", tc.name, got, tc.underscoreWant)
			}
		})
	}
}
