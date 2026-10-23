package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// namespaceFacts constructs homonyms and a local value hiding only its value parent.
func namespaceFacts() *basetypes.LexicalSnapshot {
	b := NewBuilder(point(1, 1), point(20, 1))
	local := b.AddScope(1, basetypes.LexicalBlock, point(5, 1), point(15, 1))
	for _, namespace := range []string{"", basetypes.LexicalNamespaceValue, basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMethod, basetypes.LexicalNamespaceMacro} {
		at := point(2, 3)
		kind := map[string]string{"": basetypes.LexicalVariable, basetypes.LexicalNamespaceValue: basetypes.LexicalField,
			basetypes.LexicalNamespaceType: basetypes.LexicalType, basetypes.LexicalNamespaceMethod: basetypes.LexicalFunction, basetypes.LexicalNamespaceMacro: basetypes.LexicalFunction}[namespace]
		b.AddBinding(basetypes.LexicalBindingFact{Name: "Item", Namespace: namespace, ScopeID: 1,
			Kind: kind, Declaration: at, VisibleFrom: point(1, 1), InitializedAt: &at, Stable: true})
	}
	at, initialized := point(7, 4), point(7, 20)
	b.AddBinding(basetypes.LexicalBindingFact{Name: "Item", Namespace: basetypes.LexicalNamespaceValue,
		ScopeID: local, Kind: basetypes.LexicalVariable, Declaration: at, VisibleFrom: at, InitializedAt: &initialized})
	b.Snapshot.Bindings[3].AdditionalDeclarations = []basetypes.LexicalPosition{point(3, 3)}
	return b.Snapshot
}

// TestNamespaceLookup verifies category isolation, initialization, and actual declaration identities.
func TestNamespaceLookup(t *testing.T) {
	index, err := New(namespaceFacts())
	require.NoError(t, err)
	for _, tc := range []struct {
		name, namespace, state, kind string
		at, declaration              basetypes.LexicalPosition
	}{
		{"default", "", basetypes.LexicalBound, basetypes.LexicalVariable, point(8, 1), point(2, 3)},
		{"value before local", basetypes.LexicalNamespaceValue, basetypes.LexicalBound, basetypes.LexicalField, point(6, 1), point(2, 3)},
		{"value initializer", basetypes.LexicalNamespaceValue, basetypes.LexicalUninitialized, basetypes.LexicalVariable, point(7, 10), point(7, 4)},
		{"value initialized", basetypes.LexicalNamespaceValue, basetypes.LexicalBound, basetypes.LexicalVariable, point(8, 1), point(7, 4)},
		{"type", basetypes.LexicalNamespaceType, basetypes.LexicalBound, basetypes.LexicalType, point(8, 1), point(2, 3)},
		{"method", basetypes.LexicalNamespaceMethod, basetypes.LexicalBound, basetypes.LexicalFunction, point(8, 1), point(2, 3)},
		{"macro", basetypes.LexicalNamespaceMacro, basetypes.LexicalBound, basetypes.LexicalFunction, point(8, 1), point(2, 3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := index.LookupNamespace("Item", tc.namespace, tc.at)
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.namespace, got.Binding.Namespace)
			require.Equal(t, tc.kind, got.Binding.Kind)
			require.Equal(t, tc.declaration, got.Binding.Declaration)
		})
	}
	require.Equal(t, index.Lookup("Item", point(8, 1)), index.LookupNamespace("Item", "", point(8, 1)))
	require.Equal(t, basetypes.LexicalAbsent, index.LookupNamespace("missing", basetypes.LexicalNamespaceMethod, point(8, 1)).State)
}

// TestNamespaceBuilder keeps stable indices without merging distinct categories.
func TestNamespaceBuilder(t *testing.T) {
	b := NewBuilder(point(1, 1), point(20, 1))
	for i, namespace := range []string{"", basetypes.LexicalNamespaceValue, basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMethod, basetypes.LexicalNamespaceMacro} {
		binding := basetypes.LexicalBindingFact{Name: "Item", Namespace: namespace, ScopeID: 1}
		require.Equal(t, i, b.AddBinding(binding))
		require.Equal(t, i, b.AddBinding(binding))
		got, exists := b.BindingNamespace(1, "Item", namespace)
		require.True(t, exists)
		require.Equal(t, i, got)
	}
	got, exists := b.Binding(1, "Item")
	require.True(t, exists)
	require.Zero(t, got)
	_, exists = b.BindingNamespace(1, "missing", basetypes.LexicalNamespaceType)
	require.False(t, exists)
}

// TestNamespaceCodecIsolation preserves category redirects, writes, and detached overload identities.
func TestNamespaceCodecIsolation(t *testing.T) {
	facts := namespaceFacts()
	facts.Redirects = []basetypes.LexicalRedirectFact{
		{Name: "Item", Namespace: basetypes.LexicalNamespaceValue, ScopeID: 2, TargetScopeID: 1},
		{Name: "Item", Namespace: basetypes.LexicalNamespaceType, ScopeID: 2, TargetScopeID: 1},
		{Name: "Item", Namespace: basetypes.LexicalNamespaceMacro, ScopeID: 2, TargetScopeID: 1},
	}
	facts.NameWrites = []basetypes.LexicalNameWriteFact{{Namespace: basetypes.LexicalNamespaceValue, ScopeID: 1, At: point(2, 1), Wildcard: true}}
	wire, err := Encode(facts)
	require.NoError(t, err)
	require.Contains(t, wire, `"namespace":"method"`)
	index, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	bindings, complete := index.FileBindings()
	require.True(t, complete)
	require.Equal(t, facts.Bindings[:5], bindings)
	require.Equal(t, point(2, 3), index.LookupNamespace("Item", basetypes.LexicalNamespaceMacro, point(8, 1)).Binding.Declaration)
	require.Equal(t, point(2, 3), index.LookupNamespace("Item", basetypes.LexicalNamespaceValue, point(8, 1)).Binding.Declaration)
	facts.Bindings[3].AdditionalDeclarations[0] = point(19, 1)
	got := index.LookupNamespace("Item", basetypes.LexicalNamespaceMethod, point(8, 1))
	require.Equal(t, []basetypes.LexicalPosition{point(3, 3)}, got.Binding.AdditionalDeclarations)
	got.Binding.AdditionalDeclarations[0] = point(18, 1)
	require.Equal(t, []basetypes.LexicalPosition{point(3, 3)}, index.LookupNamespace("Item", basetypes.LexicalNamespaceMethod, point(8, 1)).Binding.AdditionalDeclarations)
	require.Equal(t, basetypes.LexicalUnknown, index.LookupNamespace("missing", basetypes.LexicalNamespaceValue, point(8, 1)).State)
	require.Equal(t, basetypes.LexicalAbsent, index.LookupNamespace("missing", basetypes.LexicalNamespaceMethod, point(8, 1)).State)
	require.Equal(t, basetypes.LexicalAbsent, index.Lookup("missing", point(8, 1)).State)
}

// TestNamespaceValidation rejects corrupt categories and preserves uncertainty for unsupported queries.
func TestNamespaceValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*basetypes.LexicalSnapshot)
	}{
		{"binding", func(s *basetypes.LexicalSnapshot) { s.Bindings[0].Namespace = "unsupported" }},
		{"redirect", func(s *basetypes.LexicalSnapshot) {
			s.Redirects = []basetypes.LexicalRedirectFact{{Name: "Item", Namespace: "unsupported", ScopeID: 2, TargetScopeID: 1}}
		}},
		{"write", func(s *basetypes.LexicalSnapshot) {
			s.NameWrites = []basetypes.LexicalNameWriteFact{{Name: "Item", Namespace: "unsupported", ScopeID: 1, At: point(2, 1)}}
		}},
		{"cycle", func(s *basetypes.LexicalSnapshot) {
			s.Redirects = []basetypes.LexicalRedirectFact{{Name: "Item", Namespace: basetypes.LexicalNamespaceMethod, ScopeID: 2, TargetScopeID: 2}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := namespaceFacts()
			tc.change(facts)
			_, err := New(facts)
			require.Error(t, err)
		})
	}
	index, err := New(namespaceFacts())
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalUnknown, index.LookupNamespace("Item", "unsupported", point(8, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, (*Index)(nil).LookupNamespace("Item", basetypes.LexicalNamespaceType, point(8, 1)).State)
	facts := namespaceFacts()
	facts.Complete = false
	index, err = New(facts)
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalUnknown, index.LookupNamespace("missing", basetypes.LexicalNamespaceMethod, point(8, 1)).State)
}

// TestNamespaceMissingSlots never substitutes another category for a missing declaration.
func TestNamespaceMissingSlots(t *testing.T) {
	for _, namespace := range []string{"", basetypes.LexicalNamespaceValue, basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMethod} {
		t.Run(namespace, func(t *testing.T) {
			facts := namespaceFacts()
			var kept []basetypes.LexicalBindingFact
			for _, binding := range facts.Bindings {
				if binding.Namespace != namespace {
					kept = append(kept, binding)
				}
			}
			facts.Bindings = kept
			index, err := New(facts)
			require.NoError(t, err)
			require.Equal(t, basetypes.LexicalLookup{State: basetypes.LexicalAbsent}, index.LookupNamespace("Item", namespace, point(8, 1)))
		})
	}
}
