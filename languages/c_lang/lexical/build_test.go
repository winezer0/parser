package lexical

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	grammar "github.com/winezer0/parser/tsitter/c"
)

// parse keeps real grammar trees alive for independent scope and declaration assertions.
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

// probePosition locates the explicit observation marker using public one-based positions.
func probePosition(source string) basetypes.LexicalPosition {
	offset := strings.Index(source, "probe")
	prefix := source[:offset]
	line := strings.Count(prefix, "\n") + 1
	last := strings.LastIndex(prefix, "\n")
	return basetypes.LexicalPosition{Line: line, Column: offset - last}
}

// TestCNameSpacesAndDeclarationPoints distinguishes each namespace and exact point of declaration.
func TestCNameSpacesAndDeclarationPoints(t *testing.T) {
	for _, tc := range []struct{ name, source, key, namespace, state, kind, typeName string }{
		{"function", `int target(int);int run(){probe();}`, "target", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"not hoisted", `int run(){probe();} int target(int);`, "target", "", basetypes.LexicalAbsent, "", ""},
		{"parameter", `struct A{int value;};int run(struct A *client){probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalParameter, "A"},
		{"pointer variable", `int target(int);int run(int (*target)(int)){probe();}`, "target", "", basetypes.LexicalBound, basetypes.LexicalParameter, "int"},
		{"tag separate", `struct Name{int field;};int Name;int run(){probe();}`, "Name", basetypes.LexicalNamespaceTag, basetypes.LexicalBound, basetypes.LexicalType, "Name"},
		{"ordinary separate", `struct Name{int field;};int Name;int run(){probe();}`, "Name", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"typedef ordinary", `typedef int Name;int run(){probe();}`, "Name", "", basetypes.LexicalBound, basetypes.LexicalType, "int"},
		{"enum ordinary", `enum Name{first=1,second=first+1};int run(){probe();}`, "second", "", basetypes.LexicalBound, basetypes.LexicalConstant, "int"},
		{"local shadow", `int value;int run(){int value=1;probe();}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"local uninitialized", `int run(){int value;probe();}`, "value", "", basetypes.LexicalUnknown, basetypes.LexicalVariable, "int"},
		{"initializer owns name", `int value;int run(){int value=probe(value);}`, "value", "", basetypes.LexicalUninitialized, basetypes.LexicalVariable, "int"},
		{"multi declarator", `int run(){int first=1,second=probe(first);}`, "first", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"later declarator absent", `int run(){int first=probe(second),second=1;}`, "second", "", basetypes.LexicalAbsent, "", ""},
		{"prototype isolated", `int target(int value);int run(){probe();}`, "value", "", basetypes.LexicalAbsent, "", ""},
		{"prototype prior parameter", `int target(int value,int values[probe(value)]);`, "value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "int"},
		{"declarator not complete", `int value;int run(){int value[probe(value)];}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"for local", `int run(){for(int value=0;probe(value);value++){} }`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"for expired", `int run(){for(int value=0;value<1;value++){}probe();}`, "value", "", basetypes.LexicalAbsent, "", ""},
		{"block expired", `int run(){ {int value=1;}probe();}`, "value", "", basetypes.LexicalAbsent, "", ""},
		{"forward label", `int run(){probe();goto done;done:return 0;}`, "done", basetypes.LexicalNamespaceLabel, basetypes.LexicalBound, basetypes.LexicalLabel, ""},
		{"label separate", `int done;int run(){probe();done:return 0;}`, "done", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"macro unknown", "#define target(x) x\nint run(){probe();}", "target", "", basetypes.LexicalUnknown, basetypes.LexicalUnknown, ""},
		{"conditional unknown", "#if OPTION\nint target(int);\n#endif\nint run(){probe();}", "target", "", basetypes.LexicalUnknown, basetypes.LexicalUnknown, "int"},
		{"static zero initialized", `int run(){static int value;probe();}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"anonymous aggregate", `struct {int value;} client;int run(){probe();}`, "client", "", basetypes.LexicalBound, basetypes.LexicalVariable, "struct {int value;}"},
		{"nested tag enclosing scope", `struct Outer{struct Inner {int value;} member;};int run(){probe();}`, "Inner", basetypes.LexicalNamespaceTag, basetypes.LexicalBound, basetypes.LexicalType, "Inner"},
		{"enum initializer before declaration", `int value;int run(){enum E{value=probe(value)};}`, "value", "", basetypes.LexicalBound, basetypes.LexicalVariable, "int"},
		{"parenthesized pointer", `int run(){int (*value)(int);probe();}`, "value", "", basetypes.LexicalUnknown, basetypes.LexicalVariable, "int"},
		{"pointer returning function", `int *run(int value){probe();}`, "value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "int"},
		{"variadic prototype", `int target(int,...);int run(){probe();}`, "target", "", basetypes.LexicalBound, basetypes.LexicalFunction, "int"},
		{"function returning pointer", `int (*run(int value))(int){probe();return 0;}`, "value", "", basetypes.LexicalBound, basetypes.LexicalParameter, "int"},
		{"old style parameter boundary", `int value;int run(value)int value;{probe();return value;}`, "value", "", basetypes.LexicalUnknown, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Build(parse(t, tc.source), []byte(tc.source))
			require.True(t, snapshot.Complete, snapshot.Diagnostics)
			query, err := shared.New(snapshot)
			require.NoError(t, err)
			selected := query.LookupNamespace(tc.key, tc.namespace, probePosition(tc.source))
			require.Equal(t, tc.state, selected.State, "%+v", selected)
			if tc.kind != "" {
				require.Equal(t, tc.kind, selected.Binding.Kind)
				require.Equal(t, tc.typeName, selected.Binding.TypeName)
			}
		})
	}
}

// TestCIncompleteInputs preserves a valid unknown index for absent or broken syntax.
func TestCIncompleteInputs(t *testing.T) {
	missing := Build(nil, nil)
	require.False(t, missing.Complete)
	_, err := shared.New(missing)
	require.NoError(t, err)
	for _, source := range []string{"", "int run( {"} {
		parser := tsitter.NewParser()
		require.NoError(t, parser.SetLanguage(grammar.GetLanguage()))
		tree, parseErr := parser.ParseCtx(context.Background(), nil, []byte(source))
		require.NoError(t, parseErr)
		snapshot := Build(tree.RootNode(), []byte(source))
		_, indexErr := shared.New(snapshot)
		require.NoError(t, indexErr)
		require.Equal(t, source == "", snapshot.Complete)
		tree.Close()
		parser.Close()
	}
	require.Nil(t, DeclaratorIdentifier(nil))
	require.False(t, DeclaratorIsFunction(nil))
}

// TestCMemberAndTagIdentity retains independent aggregate member scopes and exact tokens.
func TestCMemberAndTagIdentity(t *testing.T) {
	source := `struct A{int value;};struct B{long value;};int run(){struct A *client;return 0;}`
	snapshot := Build(parse(t, source), []byte(source))
	_, err := shared.New(snapshot)
	require.NoError(t, err)
	members := []basetypes.LexicalBindingFact{}
	tags := []basetypes.LexicalBindingFact{}
	for _, binding := range snapshot.Bindings {
		if binding.Namespace == basetypes.LexicalNamespaceMember {
			members = append(members, binding)
		}
		if binding.Namespace == basetypes.LexicalNamespaceTag {
			tags = append(tags, binding)
		}
	}
	require.Len(t, members, 2)
	require.Equal(t, "value", members[0].Name)
	require.Equal(t, "int", members[0].TypeName)
	require.Equal(t, "long", members[1].TypeName)
	require.NotEqual(t, members[0].ScopeID, members[1].ScopeID)
	require.Equal(t, basetypes.LexicalPosition{Line: 1, Column: 14}, members[0].Declaration)
	require.Len(t, tags, 2, "tag reference must not create a second declaration")
}
