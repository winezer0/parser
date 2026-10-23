package lexical_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/typescript"
)

// TestExtractorBoundaryDecisions checks declaration identity and uncertainty independently of graph ownership.
func TestExtractorBoundaryDecisions(t *testing.T) {
	cases := []struct {
		name, source, probe, declaration, want string
		extractor                              basetypes.Extractor
	}{
		{"go parameter", "package p\nfunc f(len func(string) int) { len(\"1\") }", "len(\"1\")", "len func", `["bound","parameter","len",2,8,false,false]`, golang.NewGoExtractor()},
		{"go RHS", "package p\nfunc f() { len := len(\"1\"); _ = len }", "len(\"1\")", "", `["absent","","",0,0,false,false]`, golang.NewGoExtractor()},
		{"python parameter", "def f(len):\n    len('1')\n", "len('1')", "len):", `["bound","parameter","len",1,7,false,false]`, python.NewPythonExtractor()},
		{"python future", "def f():\n    len('1')\n    len = value\n", "len('1')", "len =", `["uninitialized","variable","len",3,5,false,false]`, python.NewPythonExtractor()},
		{"javascript parameter", "function f(parseInt){parseInt('1');}", "parseInt('1')", "parseInt){", `["bound","parameter","parseInt",1,12,false,false]`, javascript.NewJavaScriptExtractor()},
		{"javascript closure", "function f(){parseInt('1');} let parseInt=value;", "parseInt('1')", "parseInt=value", `["unknown","variable","parseInt",1,34,true,false]`, javascript.NewJavaScriptExtractor()},
		{"typescript parameter", "function f(parseInt:(x:string)=>number){parseInt('1');}", "parseInt('1')", "parseInt:", `["bound","parameter","parseInt",1,12,false,false]`, typescript.NewTypeScriptExtractor()},
		{"typescript TDZ", "parseInt('1'); let parseInt=value;", "parseInt('1')", "parseInt=value", `["uninitialized","variable","parseInt",1,20,false,false]`, typescript.NewTypeScriptExtractor()},
		{"kotlin parameter", "fun f(println: () -> Unit) { println() }", "println()", "println:", `["bound","parameter","println",1,7,false,false]`, kotlin.NewKotlinExtractor()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			extension := tc.extractor.Extensions()[0]
			result, err := tc.extractor.Extract("boundary"+extension, []byte(tc.source), nil)
			require.NoError(t, err)
			require.True(t, result.LexicalSnapshot.Complete)
			require.Empty(t, result.LexicalSnapshot.Diagnostics)
			prefix := tc.source[:strings.Index(tc.source, tc.probe)]
			at := basetypes.LexicalPosition{Line: strings.Count(prefix, "\n") + 1, Column: len(prefix) - strings.LastIndex(prefix, "\n")}
			got := result.LexicalIndex.Lookup(strings.Split(tc.probe, "(")[0], at)
			require.Empty(t, got.Binding.Namespace)
			if tc.declaration != "" {
				line := strings.Split(tc.source, "\n")[got.Binding.Declaration.Line-1]
				require.True(t, strings.HasPrefix(line[got.Binding.Declaration.Column-1:], tc.declaration))
			}
			decision := []any{got.State, got.Binding.Kind, got.Binding.Name, got.Binding.Declaration.Line, got.Binding.Declaration.Column, got.Deferred, got.Dynamic}
			wire, err := json.Marshal(decision)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(wire))
		})
	}
}
