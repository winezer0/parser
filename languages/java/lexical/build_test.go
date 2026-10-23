package lexical

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
	javaGrammar "github.com/winezer0/parser/tsitter/java"
)

// TestCaptureInitializationAndConflictingImports rejects future writes and ambiguous import identities.
func TestCaptureInitializationAndConflictingImports(t *testing.T) {
	for _, test := range []struct{ name, source, query, marker, state string }{
		{"capture before initialization", "class C { void f() { String x; Runnable r = () -> consume(x); x = \"later\"; } }", "x", "consume", basetypes.LexicalUninitialized},
		{"capture after initialization", "class C { void f() { String x = \"ready\"; Runnable r = () -> consume(x); } }", "x", "consume", basetypes.LexicalBound},
		{"conflicting imports", "import a.Same; import b.Same; class C { Same value; }", "Same", "value", basetypes.LexicalUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			index, err := shared.New(Build(parseJava(t, test.source), []byte(test.source)))
			require.NoError(t, err)
			namespace := basetypes.LexicalNamespaceValue
			if test.query == "Same" {
				namespace = basetypes.LexicalNamespaceType
			}
			at := basetypes.LexicalPosition{Line: 1, Column: strings.Index(test.source, test.marker) + 1}
			require.Equal(t, test.state, index.LookupNamespace(test.query, namespace, at).State)
		})
	}
}

// parseJava keeps the production grammar and tree alive for the test lifetime.
func parseJava(t *testing.T, source string) *tsitter.Node {
	t.Helper()
	parser := tsitter.NewParser()
	t.Cleanup(parser.Close)
	require.NoError(t, parser.SetLanguage(javaGrammar.GetLanguage()))
	tree, err := parser.ParseCtx(t.Context(), nil, []byte(source))
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	return tree.RootNode()
}

// TestFixtureQueries runs the independent J2 oracle against this package without root instrumentation.
func TestFixtureQueries(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dir := filepath.Join(filepath.Dir(file), "../../../../vulndemo/others/builtin-binding/java")
	wire, err := os.ReadFile(filepath.Join(dir, "matrix.json"))
	require.NoError(t, err)
	var matrix struct {
		Cases []struct {
			File                 string
			Complete, Diagnostic bool
			Declarations         map[string]basetypes.LexicalPosition
			Probes               []struct {
				ID, Name, Namespace, State, Kind, Declaration string
				At                                            basetypes.LexicalPosition
				Additional                                    []string
			}
		}
	}
	require.NoError(t, json.Unmarshal(wire, &matrix))
	for _, tc := range matrix.Cases {
		t.Run(tc.File, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, tc.File))
			require.NoError(t, err)
			snapshot := Build(parseJava(t, string(source)), source)
			require.Equal(t, tc.Complete, snapshot.Complete)
			require.Equal(t, tc.Diagnostic, len(snapshot.Diagnostics) > 0)
			index, err := shared.New(snapshot)
			require.NoError(t, err)
			encoded, err := shared.Encode(snapshot)
			require.NoError(t, err)
			decoded, err := shared.Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: encoded}})
			require.NoError(t, err)
			for _, probe := range tc.Probes {
				got := index.LookupNamespace(probe.Name, probe.Namespace, probe.At)
				require.Equal(t, probe.State, got.State, probe.ID)
				require.Equal(t, got, decoded.LookupNamespace(probe.Name, probe.Namespace, probe.At))
				if probe.Declaration == "" {
					continue
				}
				require.Equal(t, probe.Kind, got.Binding.Kind)
				require.Equal(t, probe.Namespace, got.Binding.Namespace)
				require.Equal(t, tc.Declarations[probe.Declaration], got.Binding.Declaration)
				var extra []basetypes.LexicalPosition
				for _, id := range probe.Additional {
					extra = append(extra, tc.Declarations[id])
				}
				require.ElementsMatch(t, extra, got.Binding.AdditionalDeclarations)
			}
		})
	}
}

// TestIncompleteAndEmptyInput keeps malformed and missing syntax conservative.
func TestIncompleteAndEmptyInput(t *testing.T) {
	require.False(t, Build(nil, nil).Complete)
	for _, source := range []string{"class C {", ""} {
		snapshot := Build(parseJava(t, source), []byte(source))
		index, err := shared.New(snapshot)
		require.NoError(t, err)
		want := basetypes.LexicalUnknown
		if source == "" {
			want = basetypes.LexicalAbsent
		}
		require.Equal(t, want, index.LookupNamespace("x", basetypes.LexicalNamespaceValue, basetypes.LexicalPosition{Line: 1, Column: 1}).State)
	}
}

// TestDeclarationForms checks implicit record fields, enum constants, anonymous classes and assignments.
func TestDeclarationForms(t *testing.T) {
	const source = `import java.util.*;
import static java.util.Collections.emptyList;
interface I { void method(); }
enum E { A; int field; }
record R(Object item) {}
class C<T> {
 <U> C(U value) {}
 Object f(String... rest) {
  int uninitialized;
  uninitialized=1;
  Object task = new Object() { int field; void use() {} };
  java.util.function.Function<Object,Object> f = x -> x;
  java.util.function.BiFunction<Object,Object,Object> g = (x,y) -> y;
  java.util.function.Function<Object,Object> h = (Object z) -> z;
  for (int n=0;n<1;n++) {}
  while (false) {}
  return rest;
 }
}`
	snapshot := Build(parseJava(t, source), []byte(source))
	require.True(t, snapshot.Complete)
	_, err := shared.New(snapshot)
	require.NoError(t, err)
	kinds := map[string]string{}
	implicit := false
	events := false
	for _, fact := range snapshot.Bindings {
		kinds[fact.Name] = fact.Kind
		if fact.Name == "item" {
			implicit = fact.Implicit
			require.Equal(t, basetypes.LexicalPosition{}, fact.Declaration)
		}
		if fact.Name == "uninitialized" {
			events = len(fact.Events) == 1
			require.Equal(t, basetypes.LexicalBound, fact.Events[0].State)
		}
	}
	require.True(t, implicit)
	require.True(t, events)
	require.Equal(t, basetypes.LexicalConstant, kinds["A"])
	require.Equal(t, basetypes.LexicalParameter, kinds["rest"])
	require.Equal(t, basetypes.LexicalParameter, kinds["x"])
	require.Equal(t, basetypes.LexicalParameter, kinds["z"])
	require.Equal(t, basetypes.LexicalType, kinds["U"])
}

// TestPatternComposition checks both reaching paths, early throws and unsupported flow diagnostics.
func TestPatternComposition(t *testing.T) {
	for _, source := range []string{
		"class C { void f(Object o) { if (o instanceof String s) { throw new Error(); } else { return; } } }",
		"class C { void f(Object o) { if (!(o instanceof String s)) {} else { throw new Error(); } } }",
		"class C { boolean f(Object o) { return (o instanceof String s && s.isEmpty()) || (o instanceof String t && t.isEmpty()); } }",
		"class C { boolean f(Object o) { return +1 > 0; } }",
	} {
		snapshot := Build(parseJava(t, source), []byte(source))
		require.True(t, snapshot.Complete)
		_, err := shared.New(snapshot)
		require.NoError(t, err)
	}
	for _, statement := range []string{
		"while (o instanceof String s) { consume(s); }",
		"for (;o instanceof String s;) { consume(s); }",
		"boolean x = o instanceof String s ? s.isEmpty() : false;",
		"switch (o) { case String s -> consume(s); default -> {} }",
	} {
		source := "class C { void f(Object o) { " + statement + " } void consume(Object x) {} }"
		snapshot := Build(parseJava(t, source), []byte(source))
		require.False(t, snapshot.Complete, statement)
		require.NotEmpty(t, snapshot.Diagnostics)
		index, err := shared.New(snapshot)
		require.NoError(t, err)
		require.Equal(t, basetypes.LexicalUnknown, index.LookupNamespace("s", basetypes.LexicalNamespaceValue, basetypes.LexicalPosition{Line: 1, Column: 40}).State)
	}
}

// TestSnapshotDetachmentAndDeterminism rejects map-order drift and mutable query results.
func TestSnapshotDetachmentAndDeterminism(t *testing.T) {
	const source = "class C { void f(Object a,Object b) { if (a instanceof String x && b instanceof String y) { x.isEmpty(); y.isEmpty(); } } }"
	root := parseJava(t, source)
	snapshot := Build(root, []byte(source))
	first, err := shared.Encode(snapshot)
	require.NoError(t, err)
	for range 10 {
		wire, err := shared.Encode(Build(root, []byte(source)))
		require.NoError(t, err)
		require.Equal(t, first, wire)
	}
	index, err := shared.New(snapshot)
	require.NoError(t, err)
	for i := range snapshot.Bindings {
		snapshot.Bindings[i].Name = "mutated"
	}
	got := index.LookupNamespace("a", basetypes.LexicalNamespaceValue, basetypes.LexicalPosition{Line: 1, Column: 110})
	require.Equal(t, "a", got.Binding.Name)
	got.Binding.InitializedAt.Line = 999
	require.NotEqual(t, 999, index.LookupNamespace("a", basetypes.LexicalNamespaceValue, basetypes.LexicalPosition{Line: 1, Column: 110}).Binding.InitializedAt.Line)
}
