package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestNameWritesRoundTrip checks activation, delayed lookup, shadowing, and detached facts.
func TestNameWritesRoundTrip(t *testing.T) {
	b := NewBuilder(point(1, 1), point(30, 1))
	fn := b.AddScope(1, basetypes.LexicalFunction, point(10, 1), point(20, 1))
	b.Snapshot.Scopes[fn-1].Deferred = true
	from := point(4, 1)
	b.Snapshot.NameWrites = []basetypes.LexicalNameWriteFact{
		{Name: "parseInt", ScopeID: 1, At: point(8, 1), EffectiveFrom: &from},
		{Name: "later", ScopeID: fn, At: point(18, 1), Deferred: true},
	}
	wire, err := Encode(b.Snapshot)
	require.NoError(t, err)
	query, err := Decode(&basetypes.Node{Meta: map[string]any{basetypes.MetaLexicalSnapshot: wire}})
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalAbsent, query.Lookup("parseInt", point(3, 1)).State)
	require.Equal(t, basetypes.LexicalLookup{State: basetypes.LexicalUnknown, Dynamic: true}, query.Lookup("parseInt", point(4, 1)))
	require.Equal(t, basetypes.LexicalAbsent, query.Lookup("other", point(9, 1)).State)
	require.Equal(t, basetypes.LexicalLookup{State: basetypes.LexicalUnknown, Dynamic: true, Deferred: true}, query.Lookup("later", point(2, 1)))
	index, err := New(b.Snapshot)
	require.NoError(t, err)
	from.Line = 1
	b.Snapshot.NameWrites[0].Name = "changed"
	require.Equal(t, basetypes.LexicalAbsent, index.Lookup("parseInt", point(3, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, index.Lookup("parseInt", point(5, 1)).State)
	b.Snapshot.NameWrites = []basetypes.LexicalNameWriteFact{{ScopeID: 1, At: point(25, 1), Wildcard: true}}
	start := point(10, 1)
	b.AddBinding(basetypes.LexicalBindingFact{Name: "parseInt", ScopeID: fn, Kind: basetypes.LexicalParameter, Declaration: start, VisibleFrom: start, InitializedAt: &start})
	index, err = New(b.Snapshot)
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalBound, index.Lookup("parseInt", point(11, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, index.Lookup("other", point(11, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, index.Lookup("other", point(26, 1)).State)
}

// TestNameWriteValidation rejects malformed persisted write facts with deterministic errors.
func TestNameWriteValidation(t *testing.T) {
	bad := point(0, 1)
	after := point(29, 1)
	for _, write := range []basetypes.LexicalNameWriteFact{
		{Name: "x", ScopeID: 99, At: point(3, 1)},
		{ScopeID: 1, At: point(3, 1)},
		{Name: "x", Wildcard: true, ScopeID: 1, At: point(3, 1)},
		{Name: "x", ScopeID: 1, At: point(0, 1)},
		{Name: "x", ScopeID: 1, At: point(31, 1)},
		{Name: "x", ScopeID: 1, At: point(3, 1), EffectiveFrom: &bad},
		{Name: "x", ScopeID: 1, At: point(3, 1), EffectiveFrom: &after},
	} {
		b := NewBuilder(point(1, 1), point(30, 1))
		b.Snapshot.NameWrites = []basetypes.LexicalNameWriteFact{write}
		_, err := New(b.Snapshot)
		require.Error(t, err)
	}
}
