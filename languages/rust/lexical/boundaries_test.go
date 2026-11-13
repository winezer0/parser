package lexical

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestRustClosureDeclarationEvidence exposes only stable direct initializer positions.
func TestRustClosureDeclarationEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         bool
	}{
		{"direct", "fn run(){ let c=|| 1; c(); }", true},
		{"mutable", "fn run(){ let mut c=|| 1; c(); }", false},
		{"reassigned", "fn run(){ let c=|| 1; c=|| 2; c(); }", false},
		{"conditional", "fn run(){ let c; if flag { c=|| 1; } c(); }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			lookup := query.Lookup("c", basetypes.LexicalPosition{Line: 1, Column: strings.LastIndex(tc.source, "c();") + 1})
			if !tc.want {
				require.Nil(t, lookup.Binding.CallableDeclaration)
				return
			}
			require.Equal(t, &basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "||") + 1}, lookup.Binding.CallableDeclaration)
		})
	}
}

// TestRustPatternAndExecutionBoundaries rejects categories requiring absent semantic evidence.
func TestRustPatternAndExecutionBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, source, query, namespace, marker, state string }{
		{"imported constant", "use other::KEY; fn run(){ match v { KEY => use_it(KEY) } }", "KEY", "", "use_it", basetypes.LexicalUnknown},
		{"prelude variant", "fn run(){ match v { None => use_it(None) } }", "None", "", "use_it", basetypes.LexicalUnknown},
		{"unit constructor", "struct Key; fn run(){ match v { Key => use_it(Key) } }", "Key", "", "use_it", basetypes.LexicalUnknown},
		{"let chain", "fn run(x:A){ if let Some(x)=v && check(x) { use_it(x); } }", "x", "", "use_it", basetypes.LexicalUnknown},
		{"alternative pattern", "fn run(){ match v { Some(x) | Other(x) => use_it(x) } }", "x", "", "use_it", basetypes.LexicalUnknown},
		{"struct labels", "struct S { label:i32 } fn run(){ let S { label: value } = v; use_it(label); }", "label", "", "use_it", basetypes.LexicalAbsent},
		{"struct binding", "struct S { label:i32 } fn run(){ let S { label: value } = v; use_it(value); }", "value", "", "use_it", basetypes.LexicalBound},
		{"struct shorthand", "struct S { value:i32 } fn run(){ let S { value } = v; use_it(value); }", "value", "", "use_it", basetypes.LexicalBound},
		{"path pattern", "fn run(){ match v { other::KEY => use_it(KEY) } }", "KEY", "", "use_it", basetypes.LexicalAbsent},
		{"label", "fn run(){ 'label: loop { use_it(label); break 'label; } }", "label", "", "use_it", basetypes.LexicalAbsent},
		{"self value", "struct S {} impl S { fn run(&self){ use_it(self); } }", "self", "", "use_it", basetypes.LexicalBound},
		{"Self type", "struct S {} impl S { fn run(&self){ use_it(self); } }", "Self", basetypes.LexicalNamespaceType, "use_it", basetypes.LexicalBound},
		{"impl generic", "struct S<T>{x:T} impl<T> S<T> { fn run(&self,x:T){ use_it(x); } }", "T", basetypes.LexicalNamespaceType, "use_it", basetypes.LexicalBound},
		{"nested generic boundary", "fn run<T>(){ fn nested(){ use_it(T); } }", "T", basetypes.LexicalNamespaceType, "use_it", basetypes.LexicalAbsent},
		{"nested Self boundary", "struct S {} impl S { fn run(){ fn nested(){ use_it(Self); } } }", "Self", basetypes.LexicalNamespaceType, "use_it", basetypes.LexicalAbsent},
		{"uninitialized", "fn run(){ let x:i32; use_it(x); }", "x", "", "use_it", basetypes.LexicalUninitialized},
		{"direct assignment", "fn run(){ let x:i32; x=1; use_it(x); }", "x", "", "use_it", basetypes.LexicalBound},
		{"conditional assignment", "fn run(){ let x:i32; if flag { x=1; } use_it(x); }", "x", "", "use_it", basetypes.LexicalUnknown},
		{"initialized conditional assignment", "fn run(){ let mut x=0; if flag { x=1; } use_it(x); }", "x", "", "use_it", basetypes.LexicalBound},
		{"initialized loop assignment", "fn run(){ let mut x=0; while flag { x=1; } use_it(x); }", "x", "", "use_it", basetypes.LexicalBound},
		{"deferred assignment", "fn run(){ let mut x:i32; let c=|| {x=1;}; use_it(x); }", "x", "", "use_it", basetypes.LexicalUnknown},
		{"initialized deferred boundary", "fn run(){ let mut x=0; let c=|| {x=1;}; use_it(x); }", "x", "", "use_it", basetypes.LexicalUnknown},
		{"expression macro", "fn run(x:i32){ let y=todo!(); use_it(x); }", "x", "", "use_it", basetypes.LexicalBound},
		{"macro textual boundary", "macro_rules! sample { () => {} } fn run(){ use_it(sample); }", "sample", basetypes.LexicalNamespaceMacro, "use_it", basetypes.LexicalAbsent},
		{"group rename", "use other::{model::{Thing as T}, helper}; fn run(){ use_it(T); }", "T", basetypes.LexicalNamespaceType, "use_it", basetypes.LexicalBound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			lookup := query.LookupNamespace(tc.query, tc.namespace, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, tc.marker) + 1})
			require.Equal(t, tc.state, lookup.State, "%+v", lookup)
		})
	}
}

// TestRustInvalidSyntaxAndEmptyFile preserve explicit incomplete snapshots.
func TestRustInvalidSyntaxAndEmptyFile(t *testing.T) {
	require.False(t, Build(nil, nil).Complete)
	require.True(t, Build(parse(t, ""), nil).Complete)
}
