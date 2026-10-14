package golang

import (
	"testing"

	sitter "github.com/winezer0/parser/tsitter"
)

// TestGoSingleReturnLiteralEvidence accepts only an unambiguous single literal return.
func TestGoSingleReturnLiteralEvidence(t *testing.T) {
	for _, tc := range []struct {
		body, value string
		ok          bool
	}{
		{`return "a\x2fb"`, "a/b", true},
		{"// comment\nreturn `raw\\name`", `raw\name`, true},
		{`return variable`, "", false},
		{`return "first", "second"`, "", false},
		{`var name string; return "fixed"`, "", false},
		{`if flag { return "one" }; return "two"`, "", false},
		{`return`, "", false},
		{``, "", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			src := []byte("package demo\nfunc name() string {" + tc.body + "}")
			root := parseGo(t, string(src))
			var fn *sitter.Node
			walkAST(root, func(n *sitter.Node) bool {
				if n.Type() == "function_declaration" {
					fn = n
					return false
				}
				return true
			})
			if fn == nil {
				t.Fatal("missing function")
			}
			value, ok := goFuncSingleReturnLiteral(fn, src)
			if value != tc.value || ok != tc.ok {
				t.Fatalf("return=(%q,%t), want (%q,%t)", value, ok, tc.value, tc.ok)
			}
		})
	}
}
