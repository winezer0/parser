package docs

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestUTF8Prefix checks byte budgets and preserves original bytes without adding markers.
func TestUTF8Prefix(t *testing.T) {
	for _, test := range []struct {
		name, text string
		maxBytes   int
		want       string
	}{
		{"empty", "", 1, ""},
		{"zero_budget", "abc", 0, ""},
		{"negative_budget", "abc", -1, ""},
		{"short", "abc", 8, "abc"},
		{"exact", "abc", 3, "abc"},
		{"ascii_cut", "abcdef", 3, "abc"},
		{"two_byte_partial", "ab¢Z", 3, "ab"},
		{"two_byte_complete", "ab¢Z", 4, "ab¢"},
		{"three_byte_first", "ab—Z", 3, "ab"},
		{"three_byte_second", "ab—Z", 4, "ab"},
		{"three_byte_complete", "ab—Z", 5, "ab—"},
		{"four_byte_first", "ab😀Z", 3, "ab"},
		{"four_byte_second", "ab😀Z", 4, "ab"},
		{"four_byte_third", "ab😀Z", 5, "ab"},
		{"four_byte_complete", "ab😀Z", 6, "ab😀"},
		{"character_exceeds_budget", "😀", 3, ""},
		{"chinese_complete", "中文", 3, "中"},
		{"invalid_short_input_unchanged", "a\xffb", 8, "a\xffb"},
		{"invalid_prefix_unchanged", "a\xffbc", 3, "a\xffb"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := UTF8Prefix(test.text, test.maxBytes)
			if got != test.want {
				t.Fatalf("UTF8Prefix() = %q, want %q", got, test.want)
			}
			if utf8.ValidString(test.text) && !utf8.ValidString(got) {
				t.Fatal("valid input produced invalid UTF-8")
			}
		})
	}
}

// TestTruncateDocPreservesPolicy retains the common helper's 400-byte prefix and marker.
func TestTruncateDocPreservesPolicy(t *testing.T) {
	for _, test := range []struct{ name, text, want string }{
		{"short", "first\nsecond", "first\nsecond"},
		{"exact", strings.Repeat("a", 400), strings.Repeat("a", 400)},
		{"ascii", strings.Repeat("a", 401), strings.Repeat("a", 400) + "…"},
		{"two_byte_partial", strings.Repeat("a", 399) + "¢tail", strings.Repeat("a", 399) + "…"},
		{"three_byte_partial", strings.Repeat("a", 398) + "—tail", strings.Repeat("a", 398) + "…"},
		{"four_byte_partial", strings.Repeat("a", 397) + "😀tail", strings.Repeat("a", 397) + "…"},
		{"invalid_short_unchanged", "a\xffb", "a\xffb"},
		{"invalid_prefix_unchanged", strings.Repeat("a", 399) + "\xfftail", strings.Repeat("a", 399) + "\xff…"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := truncateDoc(test.text); got != test.want {
				t.Fatalf("truncateDoc() = %q, want %q", got, test.want)
			}
		})
	}
}

// TestExtractDocAbovePreservesParagraphPolicy retains the common scanner's first paragraph.
func TestExtractDocAbovePreservesParagraphPolicy(t *testing.T) {
	source := []byte("// first\n// second\n//\n// later\nfunc f() {}")
	if got := ExtractDocAbove(source, 4, DocLangSlashSlash); got != "first second" {
		t.Fatalf("ExtractDocAbove() = %q, want %q", got, "first second")
	}
}
