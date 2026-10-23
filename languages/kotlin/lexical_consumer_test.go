package kotlin

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestFileInitializerRetainsBareCalls gives top-level evaluation an explicit file owner.
func TestFileInitializerRetainsBareCalls(t *testing.T) {
	const source = "val initialized = println(\"file initializer\")"
	result, err := NewKotlinExtractor().Extract("caller.kt", []byte(source), nil)
	require.NoError(t, err)
	assertCompleteKotlinLexicalFacts(t, result)
	var owners []basetypes.NodeKind
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "println" {
			owners = append(owners, basetypes.ToNodeFromID(edge.From).NodeKind)
			require.Equal(t, 1, edge.Line)
			require.Equal(t, 19, edge.SourceCol)
		}
	}
	require.Equal(t, []basetypes.NodeKind{basetypes.KindFile}, owners)
}

// TestClosureCapturesUseSelectedBindings preserves shadowed builtins and declaration order.
func TestClosureCapturesUseSelectedBindings(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		want   []string
	}{
		{"shadowed builtin", "fun caller(println: () -> Unit) {\nval callback = { println() }\n}", []string{"println"}},
		{"local shadows outer", "fun caller(value: Int) {\nval callback = {\nval value = 1\nconsume(value)\n}\n}", nil},
		{"read before local", "fun caller(value: Int) {\nval callback = {\nconsume(value)\nval value = 1\n}\n}", []string{"value"}},
		{"explicit empty parameters capture outer it", "fun caller(it: Int) {\nval callback = { -> consume(it) }\n}", []string{"it"}},
		{"implicit parameter excludes outer it", "fun caller(it: Int) {\nval callback = { consume(it) }\n}", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewKotlinExtractor().Extract("caller.kt", []byte(tc.source), nil)
			require.NoError(t, err)
			assertCompleteKotlinLexicalFacts(t, result)
			var got []string
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCaptures {
					got = append(got, basetypes.ToNodeFromID(edge.To).Name)
				}
			}
			sort.Strings(got)
			require.Equal(t, tc.want, got)
		})
	}
}

// assertCompleteKotlinLexicalFacts keeps grammar recovery separate from receiver precision tests.
func assertCompleteKotlinLexicalFacts(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	require.NotNil(t, result.LexicalSnapshot)
	require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
	require.Empty(t, result.LexicalSnapshot.Diagnostics)
}

// TestConstructorParameterUsesOneCallableIdentity checks structure and value-flow entrances.
func TestConstructorParameterUsesOneCallableIdentity(t *testing.T) {
	const source = "class Widget\nfun caller(Widget: () -> String) {\nval value = Widget()\n}\n"
	result, err := NewKotlinExtractor().Extract("caller.kt", []byte(source), nil)
	require.NoError(t, err)
	require.NotNil(t, result.LexicalIndex)
	require.True(t, result.LexicalSnapshot.Complete)
	found := false
	for _, edge := range result.Edges {
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "Widget" {
			continue
		}
		require.NotEqual(t, basetypes.EdgeInstantiates, edge.Kind)
		if edge.Kind == basetypes.EdgeCalls {
			found = true
			require.Equal(t, basetypes.KindFunction, target.NodeKind)
			require.Equal(t, "", target.TypeName)
			require.False(t, target.IsResolved)
			require.Equal(t, basetypes.SystemLayerNone, target.SystemLayer)
			require.Equal(t, 3, edge.Line)
		}
	}
	require.True(t, found)
}

// TestOrdinaryObjectTextDoesNotChangeOwnerIdentity guards the graph consumer of companion syntax.
func TestOrdinaryObjectTextDoesNotChangeOwnerIdentity(t *testing.T) {
	const source = "class Box {\nobject Item {\nval text = \"companion object\"\nfun make() {}\n}\n}\n"
	result, err := NewKotlinExtractor().Extract("caller.kt", []byte(source), nil)
	require.NoError(t, err)
	type identity struct {
		name, owner, subtype string
	}
	var actual []identity
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Item" {
			subtype, _ := node.Meta[basetypes.MetaKind].(string)
			actual = append(actual, identity{name: node.Name, subtype: subtype})
		}
		if node.Kind == basetypes.KindMethod && node.Name == "make" {
			actual = append(actual, identity{name: node.Name, owner: node.TypeName})
		}
	}
	require.Equal(t, []identity{{name: "Item", subtype: basetypes.SubKindObject}, {name: "make", owner: "Item"}}, actual)
}
