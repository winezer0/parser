package jsts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/languages/typescript"
)

type lexicalReviewCase struct{ name, source, state, kind string }

// lexicalReviewCases defines independent environment and mutation decisions.
func lexicalReviewCases() []lexicalReviewCase {
	return []lexicalReviewCase{
		{"global write", "parseInt=x=>x; parseInt('1');", "unknown", ""},
		{"write before", "parseInt('1'); parseInt=x=>x;", "absent", ""},
		{"write RHS", "parseInt=(parseInt('1'), replacement);", "absent", ""},
		{"other write", "other=x=>x; parseInt('1');", "absent", ""},
		{"conditional write", "if(flag){parseInt=replacement;} parseInt('1');", "unknown", ""},
		{"logical write", "parseInt ||= replacement; parseInt('1');", "unknown", ""},
		{"compound write", "parseInt += 1; parseInt('1');", "unknown", ""},
		{"update write", "parseInt++; parseInt('1');", "unknown", ""},
		{"loop write", "for(parseInt of values){} parseInt('1');", "unknown", ""},
		{"destructured write", "({value:parseInt}=source); parseInt('1');", "unknown", ""},
		{"deferred write", "function mutate(){parseInt=replacement;} parseInt('1');", "unknown", ""},
		{"parameter shield", "function f(parseInt){parseInt('1');} function g(){parseInt=other;}", "bound", "parameter"},
		{"local write", "function g(parseInt){parseInt=other;} parseInt('1');", "absent", ""},
		{"global member", "globalThis.parseInt=replacement; parseInt('1');", "unknown", ""},
		{"parenthesized write", "(parseInt)=replacement; parseInt('1');", "unknown", ""},
		{"parenthesized global", "(globalThis.parseInt)=replacement; parseInt('1');", "unknown", ""},
		{"parenthesized global object", "(globalThis).parseInt=replacement; parseInt('1');", "unknown", ""},
		{"rest global", "[...globalThis.parseInt]=values; parseInt('1');", "unknown", ""},
		{"nested global", "({value:[globalThis.parseInt]}=source); parseInt('1');", "unknown", ""},
		{"default RHS ordinary", "({value:other=globalThis.parseInt}=source); parseInt('1');", "absent", ""},
		{"global literal", "globalThis['parseInt']=replacement; parseInt('1');", "unknown", ""},
		{"global delete", "delete globalThis.parseInt; parseInt('1');", "unknown", ""},
		{"global dynamic", "globalThis[key]=replacement; parseInt('1');", "unknown", ""},
		{"global function slot", "function parseInt(){} globalThis.parseInt=other; parseInt('1');", "bound", "variable"},
		{"global var slot", "var parseInt=()=>1; globalThis.parseInt=other; parseInt('1');", "bound", "variable"},
		{"global deferred slot", "function parseInt(){} function mutate(){globalThis.parseInt=other;} parseInt('1');", "unknown", "function"},
		{"global dynamic slot", "function parseInt(){} globalThis[key]=other; parseInt('1');", "bound", "variable"},
		{"global lexical shield", "let parseInt=()=>1; globalThis.parseInt=other; parseInt('1');", "bound", "function"},
		{"global module shield", "export function parseInt(){} globalThis.parseInt=other; parseInt('1');", "bound", "function"},
		{"global strict slot", "'use strict'; function parseInt(){} globalThis.parseInt=other; parseInt('1');", "bound", "variable"},
		{"member ordinary", "obj.parseInt=replacement; parseInt('1');", "absent", ""},
		{"parenthesized ordinary object", "(obj).parseInt=replacement; parseInt('1');", "absent", ""},
		{"parenthesized object shield", "function f(globalThis){(globalThis).parseInt=other;} parseInt('1');", "absent", ""},
		{"member shield", "function f(globalThis){globalThis.parseInt=other;} parseInt('1');", "absent", ""},
		{"computed method", "const o = { [parseInt('1')](parseInt){} };", "absent", ""},
		{"computed class", "class C { [parseInt('1')](parseInt){} }", "absent", ""},
		{"computed getter", "const o = { get [parseInt('1')](){} };", "absent", ""},
		{"computed setter", "const o = { set [parseInt('1')](parseInt){} };", "absent", ""},
		{"computed async", "const o = { async [parseInt('1')](parseInt){} };", "absent", ""},
		{"computed generator", "class C { *[parseInt('1')](parseInt){} }", "absent", ""},
		{"computed static", "class C { static [parseInt('1')](parseInt){} }", "absent", ""},
		{"computed eval", "const o = { [(eval(code), parseInt('1'))](parseInt){} };", "unknown", ""},
		{"computed class expression", "const C=class { [parseInt('1')](parseInt){} };", "absent", ""},
		{"computed nested closure", "const o = { [((parseInt)=>parseInt('1'))(fn)](parseInt){} };", "bound", "parameter"},
		{"computed assignment", "const o = { [(parseInt=other)](){} }; parseInt('1');", "unknown", ""},
		{"method default", "const o = { [key](parseInt=parseInt('1')){} };", "uninitialized", "parameter"},
		{"computed class self", "class parseInt { [parseInt('1')](){} }", "uninitialized", "type"},
		{"instance field", "class C { field=parseInt('1'); } let parseInt=x=>x; new C();", "unknown", "variable"},
		{"instance builtin", "class C { field=parseInt('1'); }", "absent", ""},
		{"instance write", "class C { field=(parseInt=other); } parseInt('1');", "unknown", ""},
		{"static TDZ", "class C { static field=parseInt('1'); } let parseInt=x=>x;", "uninitialized", "variable"},
		{"static block TDZ", "class C { static {parseInt('1');} } let parseInt=x=>x;", "uninitialized", "variable"},
		{"static block var", "class C { static {var parseInt=other;} } parseInt('1');", "absent", ""},
		{"static self", "const C=class parseInt { static field=parseInt('1'); };", "bound", "type"},
		{"instance self", "const C=class parseInt { field=parseInt('1'); };", "bound", "type"},
		{"computed field TDZ", "class C { [parseInt('1')]=value; } let parseInt=x=>x;", "uninitialized", "variable"},
		{"static reordered", "class C { static field=(parseInt=other); [parseInt('1')](){} }", "unknown", ""},
		{"static write before class", "parseInt('1'); class C { static field=(parseInt=other); }", "absent", ""},
		{"static local reordered", "let parseInt=other; class C { static field=(parseInt=another); [parseInt('1')](){} }", "unknown", "variable"},
	}
}

// TestLexicalReviewRegressions checks execution environments through all JS/TS grammar entries.
func TestLexicalReviewRegressions(t *testing.T) {
	require.False(t, jsts.CallableOwnsEvaluation(nil, nil))
	for _, extension := range []string{"js", "jsx", "ts", "tsx"} {
		for _, tc := range lexicalReviewCases() {
			t.Run(extension+"/"+tc.name, func(t *testing.T) {
				var result *basetypes.ExtractionResult
				var err error
				if strings.HasPrefix(extension, "ts") {
					result, err = typescript.NewTypeScriptExtractor().Extract("review."+extension, []byte(tc.source), nil)
				} else {
					result, err = javascript.NewJavaScriptExtractor().Extract("review."+extension, []byte(tc.source), nil)
				}
				require.NoError(t, err)
				require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
				var diagnostics []string
				if tc.name == "computed eval" {
					diagnostics = []string{"direct JavaScript eval"}
				}
				require.Equal(t, diagnostics, result.LexicalSnapshot.Diagnostics)
				at := basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "parseInt('1')") + 1}
				got := result.LexicalIndex.Lookup("parseInt", at)
				require.Equal(t, tc.state+"/"+tc.kind, got.State+"/"+got.Binding.Kind)
			})
		}
	}
}
