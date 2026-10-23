package lexical

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/php"
)

// parse retains real PHP syntax for independently specified binding assertions.
func parse(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	p := tsitter.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(grammar.GetLanguage()))
	tree, err := p.ParseCtx(context.Background(), nil, []byte(source))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	return tree.RootNode()
}

// TestPHPBindingCategories isolates PHP variables, functions, classes, and constants.
func TestPHPBindingCategories(t *testing.T) {
	for _, tc := range []struct{ name, source, key, namespace, state, kind, typeName string }{
		{"forward function", `function run(){ probe(); } function TARGET(){}`, "target", basetypes.LexicalNamespaceFunction, basetypes.LexicalBound, basetypes.LexicalFunction, "target"},
		{"variable separate", `function target(){} function run(){ $target=1; probe(); }`, "target", basetypes.LexicalNamespaceFunction, basetypes.LexicalBound, basetypes.LexicalFunction, "target"},
		{"variable slot", `function target(){} function run(){ $target=1; probe(); }`, "$target", "", basetypes.LexicalBound, basetypes.LexicalVariable, ""},
		{"parameter", `class A{} function run(A $value){ probe(); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "A"},
		{"untyped parameter", `function run($value){ probe(); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalParameter, ""},
		{"type category", `class TARGET{} function target(){} function run(){ probe(); }`, "target", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalType, "target"},
		{"constant category", `const TARGET=1; function target(){} function run(){ probe(); }`, "TARGET", basetypes.LexicalNamespaceConstant, basetypes.LexicalBound, basetypes.LexicalConstant, ""},
		{"constant case", `const TARGET=1; function run(){ probe(); }`, "target", basetypes.LexicalNamespaceConstant, basetypes.LexicalAbsent, "", ""},
		{"variable case", `function run(){ $Value=1; probe(); }`, "$value", "", basetypes.LexicalAbsent, "", ""},
		{"ordinary isolation", `$value=new A(); function run(){ probe(); }`, "$value", "", basetypes.LexicalAbsent, "", ""},
		{"before assignment", `function run(){ probe(); $value=new A(); }`, "$value", "", basetypes.LexicalAbsent, "", ""},
		{"direct assignment", `function run(){ $value=new A(); probe(); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"copy assignment", `function run(){ $a=new A(); $value=$a; probe(); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"superglobal", `function run(){ probe(); }`, "$_GET", "", basetypes.LexicalBound, basetypes.LexicalVariable, ""},
		{"global redirect", `$value=new A(); function run(){ global $value; probe(); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"static unknown", `function run(){ static $value=new A(); probe(); }`, "$value", "", basetypes.LexicalUnknown, basetypes.LexicalVariable, ""},
		{"byvalue capture", `function run(A $value){ $c=function()use($value){ probe(); }; }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "A"},
		{"byref capture", `function run(A $value){ $c=function()use(&$value){ probe(); }; }`, "$value", "", basetypes.LexicalUnknown, basetypes.LexicalParameter, ""},
		{"uncaptured", `function run(A $value){ $c=function(){ probe(); }; }`, "$value", "", basetypes.LexicalAbsent, "", ""},
		{"arrow capture", `function run(A $value){ $c=fn()=>probe($value); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "A"},
		{"arrow parameter", `function run(A $value){ $c=fn(B $value)=>probe($value); }`, "$value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "B"},
		{"nested arrow shadow", `function run(A $value){ $c=fn()=>[fn(B $value)=>$value,probe()]; }`, "$value", "", basetypes.LexicalAbsent, "", ""},
		{"class this", `class A{function run(){ probe(); }}`, "$this", "", basetypes.LexicalBound, basetypes.LexicalParameter, "a"},
		{"static method", `class A{static function run(){ probe(); }}`, "$this", "", basetypes.LexicalAbsent, "", ""},
		{"static closure", `class A{function run(){$c=static function(){probe();};}}`, "$this", "", basetypes.LexicalAbsent, "", ""},
		{"static arrow", `class A{function run(){$c=static fn()=>probe();}}`, "$this", "", basetypes.LexicalAbsent, "", ""},
		{"closure in static method", `class A{static function run(){$c=function(){probe();};}}`, "$this", "", basetypes.LexicalAbsent, "", ""},
		{"mixed type use", `use Vendor\{Thing as Alias, function compute as target, const KEY}; function run(){ probe(); }`, "alias", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalImport, `vendor\thing`},
		{"mixed function use", `use Vendor\{Thing as Alias, function compute as target, const KEY}; function run(){ probe(); }`, "target", basetypes.LexicalNamespaceFunction, basetypes.LexicalBound, basetypes.LexicalImport, `vendor\compute`},
		{"mixed constant use", `use Vendor\{Thing as Alias, function compute as target, const KEY}; function run(){ probe(); }`, "KEY", basetypes.LexicalNamespaceConstant, basetypes.LexicalBound, basetypes.LexicalImport, `Vendor\KEY`},
		{"namespace", `namespace Demo; class A{} function run(){ probe(); }`, "a", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalType, `demo\a`},
		{"namespace isolation", `namespace One; use Vendor\A as Alias; namespace Two; function run(){ probe(); }`, "alias", basetypes.LexicalNamespaceType, basetypes.LexicalAbsent, "", ""},
		{"braced namespace", `namespace Demo { class A{} function run(){ probe(); } }`, "a", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalType, `demo\a`},
		{"dynamic variable", `function run(){ $$name=1; probe(); }`, "missing", "", basetypes.LexicalUnknown, "", ""},
		{"dynamic include", `function run(){ include $path; probe(); }`, "target", basetypes.LexicalNamespaceFunction, basetypes.LexicalUnknown, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<?php " + tc.source
			snapshot := Build(parse(t, source), []byte(source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			lookup := query.LookupNamespace(tc.key, tc.namespace, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "probe") + 1})
			require.Equal(t, tc.state, lookup.State, "%+v", lookup)
			if tc.kind != "" {
				require.Equal(t, tc.kind, lookup.Binding.Kind)
				require.Equal(t, tc.typeName, lookup.Binding.TypeName)
			}
		})
	}
}

// TestPHPExecutionBoundaries retains only receiver types proven on every joined path.
func TestPHPExecutionBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, source, key, state, typeName string }{
		{"branch body", `function run($flag){ $x=new A(); if($flag){$x=new B(); probe();} }`, "$x", basetypes.LexicalBound, "B"},
		{"else baseline", `function run($flag){ $x=new A(); if($flag){$x=new B();}else{probe();} }`, "$x", basetypes.LexicalBound, "A"},
		{"join unknown", `function run($flag){ $x=new A(); if($flag){$x=new B();} probe(); }`, "$x", basetypes.LexicalUnknown, ""},
		{"join same", `function run($flag){ $x=new A(); if($flag){$x=new B();}else{$x=new B();} probe(); }`, "$x", basetypes.LexicalBound, "B"},
		{"loop unknown", `function run($flag){ $x=new A(); while($flag){$x=new B();} probe(); }`, "$x", basetypes.LexicalUnknown, ""},
		{"loop stable", `function run($flag){ $x=new A(); while($flag){$x=new A();} probe(); }`, "$x", basetypes.LexicalBound, "A"},
		{"foreach iterable", `function run(A $item){foreach(probe($item) as $item){}}`, "$item", basetypes.LexicalBound, "A"},
		{"foreach local", `function run(A $item,$items){foreach($items as $item){probe();}}`, "$item", basetypes.LexicalBound, ""},
		{"catch", `function run(){try{}catch(A $error){probe();}}`, "$error", basetypes.LexicalBound, "A"},
		{"capture snapshot", `function run(){ $x=new A(); $c=function()use($x){probe();};$x=new B();}`, "$x", basetypes.LexicalBound, "A"},
		{"parenthesized initializer", `function run(){ $x=(new A());probe();}`, "$x", basetypes.LexicalBound, "A"},
		{"short circuit", `function run($flag){ $x=new A(); $flag && ($x=new B());probe();}`, "$x", basetypes.LexicalUnknown, ""},
		{"for update", `function run($flag){ $x=new A();for(;$flag;$x=new B()){}probe();}`, "$x", basetypes.LexicalUnknown, ""},
		{"switch body", `function run($v){$x=new A();switch($v){case 1:$x=new B();probe();break;default:break;}}`, "$x", basetypes.LexicalBound, "B"},
		{"switch fallthrough", `function run($v){$x=new A();switch($v){case 1:$x=new B();case 2:probe();break;default:break;}}`, "$x", basetypes.LexicalUnknown, ""},
		{"switch intervening break", `function run($v){$x=new A();switch($v){case 1:$x=new B();case 2:break;default:probe();}}`, "$x", basetypes.LexicalBound, "A"},
		{"switch return", `function run($v){$x=new A();switch($v){case 1:$x=new B();return;default:break;}probe();}`, "$x", basetypes.LexicalBound, "A"},
		{"switch throw", `function run($v){$x=new A();switch($v){case 1:$x=new B();throw new E();default:break;}probe();}`, "$x", basetypes.LexicalBound, "A"},
		{"switch label write", `function run($v){$x=new A();switch($v){case ($x=new B()):probe();break;}}`, "$x", basetypes.LexicalUnknown, ""},
		{"switch default label", `function run($v){$x=new A();switch($v){default:probe();break;case ($x=new B()):break;}}`, "$x", basetypes.LexicalUnknown, ""},
		{"match same", `function run($v){$x=new A();match($v){1=>$x=new B(),default=>$x=new B()};probe();}`, "$x", basetypes.LexicalBound, "B"},
		{"match label effects", `function run($v){$x=new A();match($v){($x=new B())=>0,default=>probe()};}`, "$x", basetypes.LexicalUnknown, ""},
		{"exceptional catch", `function run(){ $x=new A();try{$x=new B();throw new E();}catch(E $e){probe();}}`, "$x", basetypes.LexicalUnknown, ""},
		{"exceptional finally", `function run(){ $x=new A();try{$x=new B();}finally{probe();}}`, "$x", basetypes.LexicalUnknown, ""},
		{"deferred effect", `function run($v){$x=new A();switch($v){case 1:$c=fn()=>($x=new B());case 2:probe();break;}}`, "$x", basetypes.LexicalBound, "A"},
		{"missing prior slot", `function run($v){switch($v){case 1:$x=new B();case 2:probe();break;}}`, "$x", basetypes.LexicalUnknown, ""},
		{"empty control", `function run(){ $x=new A();switch(1){}probe();}`, "$x", basetypes.LexicalBound, "A"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<?php " + tc.source
			snapshot := Build(parse(t, source), []byte(source))
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			lookup := query.Lookup(tc.key, basetypes.LexicalPosition{Line: 1, Column: strings.Index(source, "probe") + 1})
			require.Equal(t, tc.state, lookup.State, "%+v", lookup)
			require.Equal(t, tc.typeName, lookup.Binding.TypeName)
		})
	}
}

// TestPHPExactClosureAndAssignmentIdentity proves slot reuse and stable direct initializer evidence.
func TestPHPExactClosureAndAssignmentIdentity(t *testing.T) {
	for _, tc := range []struct {
		source   string
		callable bool
	}{
		{`<?php function run(){ $c=fn()=>1; probe(); }`, true},
		{`<?php function run(){ $c=fn()=>1; $c=fn()=>2; probe(); }`, false},
	} {
		snapshot := Build(parse(t, tc.source), []byte(tc.source))
		query, err := shared.New(snapshot)
		require.NoError(t, err)
		lookup := query.Lookup("$c", basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "probe") + 1})
		require.Equal(t, basetypes.LexicalBound, lookup.State)
		require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "$c") + 1}, lookup.Binding.Declaration)
		if tc.callable {
			require.Equal(t, &basetypes.LexicalPosition{Line: 1, Column: strings.Index(tc.source, "fn()") + 1}, lookup.Binding.CallableDeclaration)
		} else {
			require.Nil(t, lookup.Binding.CallableDeclaration)
		}
	}
}

// TestPHPIncompleteSyntaxDoesNotProveAbsence rejects malformed and missing roots.
func TestPHPIncompleteSyntaxDoesNotProveAbsence(t *testing.T) {
	for _, snapshot := range []*basetypes.LexicalSnapshot{Build(nil, nil), Build(parse(t, "<?php function {"), []byte("<?php function {"))} {
		require.False(t, snapshot.Complete)
		_, err := shared.New(snapshot)
		require.NoError(t, err)
	}
}

// TestPHPRuntimeItemsCannotProveAbsence preserves unresolved registration timing.
func TestPHPRuntimeItemsCannotProveAbsence(t *testing.T) {
	for _, source := range []string{`<?php if($flag){function strlen(){}} strlen();`, `<?php function setup(){class Runtime{}} new Runtime();`} {
		snapshot := Build(parse(t, source), []byte(source))
		require.False(t, snapshot.Complete)
		query, err := shared.New(snapshot)
		require.NoError(t, err)
		require.Equal(t, basetypes.LexicalUnknown, query.LookupNamespace("strlen", basetypes.LexicalNamespaceFunction, basetypes.LexicalPosition{Line: 1, Column: len(source) - 2}).State)
	}
}
