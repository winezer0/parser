package lexical

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/cpp"
)

// TestCppSnapshotDeterministic checks producer ordering rather than normalizing away factual differences.
func TestCppSnapshotDeterministic(t *testing.T) {
	const source = `namespace B{int pick(int);}namespace A{int choose(int);}struct Right{int run(){return field;}int field;};struct Left{int run(){return field;}int field;};namespace B{int run(){return pick(1);}}namespace A{int run(){return choose(1);}}`
	root := parse(t, source)
	want, err := json.Marshal(Build(root, []byte(source)))
	require.NoError(t, err)
	for iteration := 0; iteration < 64; iteration++ {
		actual, err := json.Marshal(Build(root, []byte(source)))
		require.NoError(t, err)
		require.Equal(t, string(want), string(actual))
	}
}

// parse keeps real C++ grammar nodes alive for declaration and scope assertions.
func parse(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(grammar.GetLanguage()))
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	require.False(t, tree.RootNode().HasError(), tree.RootNode().String())
	return tree.RootNode()
}

// pointAt converts an independently located observation marker into public coordinates.
func pointAt(source, marker string) basetypes.LexicalPosition {
	offset := strings.Index(source, marker)
	prefix := source[:offset]
	return basetypes.LexicalPosition{Line: strings.Count(prefix, "\n") + 1, Column: offset - strings.LastIndex(prefix, "\n")}
}

// TestCppLexicalNamespacesAndScopes covers C++ hiding, class completion, imports, and delayed captures.
func TestCppLexicalNamespacesAndScopes(t *testing.T) {
	for _, tc := range []struct{ name, source, key, namespace, state, kind, typeName string }{
		{"parameter", `struct A{};int run(A client){probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalParameter, "A"},
		{"default class object", `struct A{};int run(){A client;probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"default alias object", `struct A{};using Alias=A;int run(){Alias client;probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "Alias"},
		{"uninitialized pointer", `struct A{};int run(){A* client;probe();}`, "client", "", basetypes.LexicalUninitialized, basetypes.LexicalVariable, "A"},
		{"uninitialized external type", `int run(){External client;probe();}`, "client", "", basetypes.LexicalUninitialized, basetypes.LexicalVariable, "External"},
		{"auto copy", `struct A{};int run(A original){auto client=original;probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"auto new", `struct A{};int run(){auto client=new A;probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"auto external new", `int run(){auto client=new External;probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "External"},
		{"auto construction", `struct A{};int run(){auto client=A();probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"auto unknown invocation", `int run(){auto client=factory();probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, ""},
		{"nested default capture", `int run(int value){auto work=[=](){return [value](){probe(value);};};}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"local shadow", `int value;int run(){int value=1;probe();}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"initializer shadow", `int value;int run(){int value=probe(value);}`, "value", "", basetypes.LexicalUninitialized, basetypes.LexicalVariable, "int"},
		{"later local absent", `int run(){probe();int value=1;}`, "value", "", basetypes.LexicalAbsent, "", ""},
		{"ordinary type hidden", `struct X{};int run(){int X=1;probe();}`, "X", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"elaborated type", `struct X{};int run(){int X=1;probe();}`, "X", basetypes.LexicalNamespaceTag, basetypes.LexicalBound, basetypes.LexicalType, "X"},
		{"type only", `struct X{};int run(){int X=1;probe();}`, "X", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalType, "X"},
		{"class complete method", `struct A{int run(){probe();return field;}int field;};`, "field", "", basetypes.LexicalBound, basetypes.LexicalField, "int"},
		{"using declaration", `namespace A{int choose(int);}int run(){using A::choose;probe();}`, "choose", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"using directive", `namespace A{int choose(int);}int run(){using namespace A;probe();}`, "choose", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"directive namespace extension", `namespace A{}using namespace A;namespace A{int choose(int);}int run(){probe();}`, "choose", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"directive cannot see future declaration", `namespace A{}using namespace A;int run(){probe();}namespace A{int choose(int);}`, "choose", "", basetypes.LexicalAbsent, "", ""},
		{"using block expires", `namespace A{int choose(int);}int run(){{using A::choose;}probe();}`, "choose", "", basetypes.LexicalAbsent, "", ""},
		{"namespace alias", `namespace A{}namespace Pick=A;int run(){probe();}`, "Pick", "", basetypes.LexicalBound, basetypes.LexicalImport, "A"},
		{"namespace reopening", `namespace A{int choose(int);}namespace A{int run(){probe();}}`, "choose", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"qualified function", `namespace A{int choose(int);}int run(){probe();}`, "A::choose", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"explicit capture", `struct A{};int run(A client){auto work=[client](){probe();};}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"init capture", `struct A{};int run(A client){auto work=[copy=client](){probe();};}`, "copy", "", basetypes.LexicalBound, basetypes.LexicalVariable, "A"},
		{"default capture", `struct A{};int run(A client){auto work=[=](){probe(client);};}`, "client", "", basetypes.LexicalBound, basetypes.LexicalParameter, "A"},
		{"no capture", `struct A{};int run(A client){auto work=[](){probe();};}`, "client", "", basetypes.LexicalAbsent, "", ""},
		{"lambda parameter", `int run(){auto work=[](int own){probe();};}`, "own", "", basetypes.LexicalBound, basetypes.LexicalParameter, "int"},
		{"range iterable outer", `int value;int run(){for(auto value:probe(value)){} }`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"range body", `int run(){for(auto value:items){probe();}}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, ""},
		{"structured binding", `int run(){auto [left,right]=pair;probe();}`, "left", "", basetypes.LexicalBound, basetypes.LexicalVariable, ""},
		{"dependent boundary", `template<class T>int run(T client){probe();}`, "choose", "", basetypes.LexicalUnknown, "", ""},
		{"macro boundary", "#define choose(x) x\nint run(){probe();}", "choose", "", basetypes.LexicalUnknown, basetypes.LexicalUnknown, ""},
		{"unknown directive", `int run(){using namespace Missing;probe();}`, "choose", "", basetypes.LexicalUnknown, "", ""},
		{"qualified class", `namespace A{struct X{};}int run(){probe();}`, "A::X", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalType, "A::X"},
		{"type alias", `struct X{};using Alias=X;int run(){probe();}`, "Alias", "", basetypes.LexicalBound, basetypes.LexicalType, "X"},
		{"typedef alias", `typedef int Alias;int run(){probe();}`, "Alias", "", basetypes.LexicalBound, basetypes.LexicalType, "int"},
		{"unscoped enum", `enum E{first=1,second=first+1};int run(){probe();}`, "second", "", basetypes.LexicalBound, basetypes.LexicalConstant, "int"},
		{"scoped enum hidden", `enum class E{value};int run(){probe();}`, "value", "", basetypes.LexicalAbsent, "", ""},
		{"scoped enum qualified", `enum class E{value};int run(){probe();}`, "E::value", "", basetypes.LexicalBound, basetypes.LexicalConstant, "int"},
		{"enumerator initializer outer", `int value;int run(){enum E{value=probe(value)};}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"default member initializer complete", `struct A{int early=probe(later);int later;};`, "later", "", basetypes.LexicalBound, basetypes.LexicalField, "int"},
		{"pointer not function", `int run(int (*work)(int)){probe();}`, "work", "", basetypes.LexicalBound, basetypes.LexicalParameter, "int"},
		{"unresolved import", `int run(){using Missing::choose;probe();}`, "choose", "", basetypes.LexicalBound, basetypes.LexicalImport, "Missing::choose"},
		{"reference capture", `int run(int value){auto work=[&value](){probe();};}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"empty auto initializer boundary", `int run(){auto work=[value=1](){probe();};}`, "value", "", basetypes.LexicalUnknown, basetypes.LexicalVariable, ""},
		{"conditional macro", "#if FLAG\nint choose(int);\n#endif\nint run(){probe();}", "choose", "", basetypes.LexicalUnknown, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			selected := query.LookupNamespace(tc.key, tc.namespace, pointAt(tc.source, "probe"))
			require.Equal(t, tc.state, selected.State, "%+v", selected)
			if tc.kind != "" {
				require.Equal(t, tc.kind, selected.Binding.Kind)
				require.Equal(t, tc.typeName, selected.Binding.TypeName)
			}
		})
	}
}

// TestCppEmptyAndOverloadFacts validates boundary snapshots and the exact visible overload set.
func TestCppEmptyAndOverloadFacts(t *testing.T) {
	missing := Build(nil, nil)
	require.False(t, missing.Complete)
	_, err := shared.New(missing)
	require.NoError(t, err)
	empty := Build(parse(t, ""), nil)
	_, err = shared.New(empty)
	require.NoError(t, err)
	source := `int choose(int);int choose(int,int);int run(){probe();}`
	query, err := shared.New(Build(parse(t, source), []byte(source)))
	require.NoError(t, err)
	selected := query.Lookup("choose", pointAt(source, "probe"))
	require.Equal(t, basetypes.LexicalBound, selected.State)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: 21}, selected.Binding.Declaration)
	require.Equal(t, []basetypes.LexicalPosition{{Line: 1, Column: 5}}, selected.Binding.AdditionalDeclarations)
	require.Nil(t, DeclaratorIdentifier(nil))
	require.Nil(t, DeclarationParameters(nil))
}
