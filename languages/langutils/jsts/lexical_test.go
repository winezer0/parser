package jsts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestRuntimeBindingStates shares semantic oracles across both syntax adapters.
func TestRuntimeBindingStates(t *testing.T) {
	cases := []struct{ name, source, state, kind string }{
		{"captured TDZ", "function mutate(){parseInt=1;} parseInt('1'); /* probe */ let parseInt=0;", "uninitialized", "variable"},
		{"later assignment after capture", "let parseInt=0; function mutate(){parseInt=1;} parseInt=2; parseInt('1'); /* probe */", "unknown", "variable"},
		{"direct assignment", "let parseInt=0; parseInt=1; parseInt('1'); /* probe */", "bound", "variable"},
		{"update", "let parseInt=0; parseInt++; parseInt('1'); /* probe */", "bound", "variable"},
		{"augmented", "let parseInt=0; parseInt+=1; parseInt('1'); /* probe */", "bound", "variable"},
		{"deferred outer write", "let parseInt=0; function mutate(){parseInt=1;} parseInt('1'); /* probe */", "unknown", "variable"},
		{"conditional assignment", "let parseInt=0; if(flag){parseInt=1;} parseInt('1'); /* probe */", "unknown", "variable"},
		{"logical assignment", "let parseInt=0; flag && (parseInt=1); parseInt('1'); /* probe */", "unknown", "variable"},
		{"arithmetic expression", "let parseInt=0; 1+(parseInt=1); parseInt('1'); /* probe */", "bound", "variable"},
		{"unbound assignment", "other=0; parseInt('1'); /* probe */", "absent", ""},
		{"member assignment", "obj.parseInt=0; parseInt('1'); /* probe */", "absent", ""},
		{"array rest", "const [first,...parseInt]=values; parseInt('1'); /* probe */", "bound", "variable"},
		{"assignment pattern", "const {key:parseInt=0}=values; parseInt('1'); /* probe */", "bound", "variable"},
		{"object rest", "const {...parseInt}=values; parseInt('1'); /* probe */", "bound", "variable"},
		{"method", "class C { method(parseInt){parseInt('1'); /* probe */} }", "bound", "parameter"},
		{"single arrow parameter", "const f=parseInt=>parseInt('1'); /* probe */", "bound", "parameter"},
		{"generator", "function* f(parseInt){yield parseInt('1'); /* probe */}", "bound", "parameter"},
		{"class expression", "const C=class parseInt { method(){parseInt('1'); /* probe */} };", "bound", "type"},
		{"var loop", "for(var parseInt of values){} parseInt('1'); /* probe */", "unknown", "variable"},
		{"existing loop target", "let parseInt=0; for(parseInt of values){} parseInt('1'); /* probe */", "unknown", "variable"},
		{"shadowed eval", "function f(eval){eval(code);parseInt('1'); /* probe */}", "absent", ""},
		{"default import", "import parseInt from './lib'; parseInt('1'); /* probe */", "bound", "import"},
		{"namespace import", "import * as parseInt from './lib'; parseInt('1'); /* probe */", "bound", "import"},
		{"alias import", "import {read as parseInt} from './lib'; parseInt('1'); /* probe */", "bound", "import"},
		{"commonjs const", "const parseInt=require('./lib'); function f(){parseInt('1'); /* probe */}", "bound", "import"},
		{"commonjs let", "let parseInt=require('./lib'); parseInt('1'); /* probe */", "bound", "import"},
		{"constructed value", "class Service{} const parseInt=new Service(); parseInt('1'); /* probe */", "bound", "variable"},
		{"var and function hoist", "var parseInt; parseInt('1'); /* probe */ function parseInt(x){return x;}", "bound", "function"},
		{"parameter redeclared var", "function f(parseInt){var parseInt; parseInt('1'); /* probe */}", "bound", "parameter"},
		{"loop replaces function", "function parseInt(x){return x;} for(parseInt of values){} parseInt('1'); /* probe */", "unknown", "variable"},
		{"loop body replaces function", "function parseInt(x){return x;} for(var parseInt of values){parseInt('1'); /* probe */}", "bound", "variable"},
		{"builtin", "function f(){ parseInt('1'); /* probe */ }", "absent", ""},
		{"let TDZ", "function f(){ parseInt('1'); /* probe */ let parseInt = 0; }", "uninitialized", "variable"},
		{"const self TDZ", "function f(){ const parseInt = parseInt('1'); /* probe */ }", "uninitialized", "variable"},
		{"var hoist", "function f(){ parseInt('1'); /* probe */ var parseInt = 0; }", "bound", "variable"},
		{"function hoist", "function f(){ parseInt('1'); /* probe */ function parseInt(x){return x;} }", "bound", "function"},
		{"class TDZ", "function f(){ parseInt('1'); /* probe */ class parseInt {} }", "uninitialized", "type"},
		{"class self heritage", "class parseInt extends parseInt('1') {} /* probe */", "uninitialized", "type"},
		{"parameter", "function f(parseInt){ parseInt('1'); /* probe */ }", "bound", "parameter"},
		{"parameter self default", "function f(parseInt=parseInt('1')){} /* probe */", "uninitialized", "parameter"},
		{"later parameter", "function f(x=parseInt('1'), parseInt=0){} /* probe */", "uninitialized", "parameter"},
		{"body var excluded from default", "function f(x=parseInt('1')){ var parseInt; } /* probe */", "absent", ""},
		{"block expired", "function f(){ {let parseInt=0;} parseInt('1'); /* probe */ }", "absent", ""},
		{"destructure", "function f(){ const {key:parseInt}=value; parseInt('1'); /* probe */ }", "bound", "variable"},
		{"property key excluded", "function f(){ const {parseInt:value}=source; parseInt('1'); /* probe */ }", "absent", ""},
		{"catch", "function f(){ try{}catch(parseInt){parseInt('1'); /* probe */} }", "bound", "parameter"},
		{"loop RHS TDZ", "function f(){ for(let parseInt of parseInt('1')){} } /* probe */", "uninitialized", "variable"},
		{"switch TDZ", "function f(){ switch(x){case 1:parseInt('1'); /* probe */ break;case 2:let parseInt;} }", "uninitialized", "variable"},
		{"named expression", "const f=function parseInt(){parseInt('1'); /* probe */};", "bound", "function"},
		{"expression name expires", "const f=function parseInt(){}; parseInt('1'); /* probe */", "absent", ""},
		{"captured mutable", "let parseInt=0; function f(){parseInt('1'); /* probe */}", "unknown", "variable"},
		{"generator IIFE delayed", "let parseInt=0; (function*(){parseInt('1'); /* probe */})();", "unknown", "variable"},
		{"async IIFE delayed", "let parseInt=0; (async function(){await task(); parseInt('1'); /* probe */})();", "unknown", "variable"},
		{"IIFE direct", "let parseInt=0; (function(){parseInt('1'); /* probe */})();", "bound", "variable"},
		{"strict block function", "'use strict'; {function parseInt(){}} parseInt('1'); /* probe */", "absent", ""},
		{"sloppy block function", "{function parseInt(){}} parseInt('1'); /* probe */", "unknown", "variable"},
		{"eval", "function f(){eval(code);parseInt('1'); /* probe */}", "unknown", ""},
		{"with", "with(value){parseInt('1'); /* probe */}", "unknown", ""},
		{"import", "import {parseInt} from './lib'; function f(){parseInt('1'); /* probe */}", "bound", "import"},
	}
	for _, language := range []string{"javascript", "typescript"} {
		for _, tc := range cases {
			t.Run(language+"/"+tc.name, func(t *testing.T) {
				var result *basetypes.ExtractionResult
				var err error
				if language == "javascript" {
					result, err = javascript.NewJavaScriptExtractor().Extract("source.js", []byte(tc.source), nil)
				} else {
					result, err = typescript.NewTypeScriptExtractor().Extract("source.ts", []byte(tc.source), nil)
				}
				require.NoError(t, err)
				require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
				at := basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "parseInt('1')") + 1}
				got := result.LexicalIndex.Lookup("parseInt", at)
				state, kind := tc.state, tc.kind
				if language == "typescript" && strings.HasPrefix(tc.name, "commonjs") {
					kind = basetypes.LexicalVariable
					if tc.name == "commonjs const" {
						state = basetypes.LexicalUnknown
					}
				}
				require.Equal(t, state, got.State, "at=%+v facts=%+v", at, result.LexicalSnapshot)
				if tc.kind != "" {
					require.Equal(t, kind, got.Binding.Kind)
				}
			})
		}
	}
}

// TestTypeScriptValueNamespace excludes erased declarations and retains runtime values.
func TestTypeScriptValueNamespace(t *testing.T) {
	for _, tc := range []struct{ declaration, state string }{
		{"interface parseInt {}", "absent"}, {"type parseInt = number;", "absent"},
		{"import type {parseInt} from './lib';", "absent"}, {"import {type parseInt} from './lib';", "absent"},
		{"enum parseInt { A }", "bound"}, {"namespace parseInt { export const x=0; }", "bound"},
		{"import parseInt = require('./lib');", "bound"},
	} {
		t.Run(tc.declaration, func(t *testing.T) {
			source := tc.declaration + "\nparseInt('1');\n"
			result, err := typescript.NewTypeScriptExtractor().Extract("source.ts", []byte(source), nil)
			require.NoError(t, err)
			require.True(t, result.LexicalSnapshot.Complete)
			require.Equal(t, tc.state, result.LexicalIndex.Lookup("parseInt", basetypes.LexicalPosition{Line: 2, Column: 1}).State)
		})
	}
	for _, source := range [][]byte{nil, []byte("function broken( {")} {
		facts := jsts.BuildLexicalSnapshot(nil, source, "source.mjs")
		require.False(t, facts.Complete)
		_, err := lexical.New(facts)
		require.NoError(t, err)
	}
	require.Nil(t, jsts.BindingIdentifiers(nil))
	require.False(t, jsts.CallableSyntax(nil))
	require.Equal(t, basetypes.LexicalUnknown, jsts.LexicalAt(nil, nil, "x").State)
	require.False(t, jsts.LexicalImportVisible(nil, nil, "x"))
}
