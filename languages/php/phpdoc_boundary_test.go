package php

import "testing"

// TestPHPDocExtractionBoundaries checks that only the declaration's adjacent docblock contributes type evidence.
func TestPHPDocExtractionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
		row                int
	}{
		{"one_line", "/** @return Service */\nfunction f() {}\n", "@return Service", 1},
		{"multi_line", "/**\n * @param Service $value\n * @return Service\n */\nfunction f() {}\n", "@param Service $value\n@return Service", 4},
		{"unrelated_comment", "/** @return Wrong */\n// unrelated\nfunction f() {}\n", "", 2},
		{"empty_source", "", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := extractPHPDocAbove([]byte(tc.source), tc.row)
			if got != tc.want {
				t.Errorf("doc=%q, want %q", got, tc.want)
			}
		})
	}
}

// TestPHPDocParserIgnoresIncompleteTags checks a malformed tag cannot produce a type.
func TestPHPDocParserIgnoresIncompleteTags(t *testing.T) {
	info := parsePHPDoc("@param\n@param Service $service\n@return Result\n@var Item")
	if len(info.params) != 1 || info.params[0].name != "service" || info.params[0].typ != "Service" || info.returnType != "Result" || info.varType != "Item" {
		t.Errorf("PHPDoc=%#v", info)
	}
}

// TestPHPDocMixedBlockLayout checks inline closing and opening lines around declarations.
func TestPHPDocMixedBlockLayout(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
		row                int
	}{
		{"inline_closing", "/**\n * @return Service */\nfunction f() {}\n", "@return Service", 2},
		{"inline_opening", "/** @param Service $value\n */\nfunction f($value) {}\n", "@param Service $value", 2},
		{"no_preceding_newline", "function f() {}", "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractPHPDocAbove([]byte(tc.source), tc.row); got != tc.want {
				t.Errorf("doc=%q, want %q", got, tc.want)
			}
		})
	}
}
