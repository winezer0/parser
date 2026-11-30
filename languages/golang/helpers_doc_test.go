package golang

import (
	"strings"
	"testing"
	"unicode/utf8"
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

// TestExtractDocAboveUTF8Boundary preserves Go's 500-byte multiline prefix policy.
func TestExtractDocAboveUTF8Boundary(t *testing.T) {
	for _, test := range []struct {
		name, text, want string
	}{
		{"short_unicode", "中文—😀", "中文—😀"},
		{"two_byte_complete", strings.Repeat("a", 498) + "¢tail", strings.Repeat("a", 498) + "¢"},
		{"two_byte_partial", strings.Repeat("a", 499) + "¢tail", strings.Repeat("a", 499)},
		{"three_byte_complete", strings.Repeat("a", 497) + "—tail", strings.Repeat("a", 497) + "—"},
		{"three_byte_first", strings.Repeat("a", 499) + "—tail", strings.Repeat("a", 499)},
		{"three_byte_second", strings.Repeat("a", 498) + "—tail", strings.Repeat("a", 498)},
		{"four_byte_complete", strings.Repeat("a", 496) + "😀tail", strings.Repeat("a", 496) + "😀"},
		{"four_byte_first", strings.Repeat("a", 499) + "😀tail", strings.Repeat("a", 499)},
		{"four_byte_second", strings.Repeat("a", 498) + "😀tail", strings.Repeat("a", 498)},
		{"four_byte_third", strings.Repeat("a", 497) + "😀tail", strings.Repeat("a", 497)},
		{"multiline", "first\n" + strings.Repeat("a", 492) + "—tail", "first\n" + strings.Repeat("a", 492)},
		{"invalid_input_unchanged", "a\xffb", "a\xffb"},
	} {
		t.Run(test.name, func(t *testing.T) {
			comment := "// " + strings.ReplaceAll(test.text, "\n", "\n// ")
			source := []byte(comment + "\nfunc f() {}")
			row := strings.Count(comment, "\n") + 1
			got := ExtractDocAbove(source, row, DocLangSlashSlash)
			if got != test.want {
				t.Fatalf("ExtractDocAbove() = %q, want %q", got, test.want)
			}
			if utf8.ValidString(test.text) && !utf8.ValidString(got) {
				t.Fatal("valid documentation produced invalid UTF-8")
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
