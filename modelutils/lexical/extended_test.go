package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestBuilderRedirectsAndEvaluationRegions checks independent syntax and lookup relationships.
func TestBuilderRedirectsAndEvaluationRegions(t *testing.T) {
	b := NewBuilder(point(1, 1), point(30, 1))
	class := b.AddScope(1, basetypes.LexicalClass, point(2, 1), point(20, 1))
	fn := b.AddScope(class, basetypes.LexicalFunction, point(4, 1), point(15, 1))
	parent := 1
	b.Snapshot.Scopes[fn-1].LookupParentID = &parent
	initialized := point(1, 1)
	root := b.AddBinding(basetypes.LexicalBindingFact{Name: "len", ScopeID: 1, Kind: basetypes.LexicalImport, Declaration: point(1, 1), VisibleFrom: initialized, InitializedAt: &initialized, Stable: true})
	require.Equal(t, root, b.AddBinding(b.Snapshot.Bindings[root]))
	index, found := b.Binding(1, "len")
	require.True(t, found)
	require.Equal(t, root, index)
	_, found = b.Binding(fn, "missing")
	require.False(t, found)
	b.AddBinding(basetypes.LexicalBindingFact{Name: "len", ScopeID: class, Kind: basetypes.LexicalVariable, Declaration: point(3, 1), VisibleFrom: point(2, 1), InitializedAt: &initialized})
	b.Snapshot.Regions = []basetypes.LexicalRegionFact{{Start: point(5, 1), End: point(6, 1), ScopeID: class}}
	b.Snapshot.Redirects = []basetypes.LexicalRedirectFact{{Name: "len", ScopeID: fn, TargetScopeID: 1}}
	query, err := New(b.Snapshot)
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalImport, query.Lookup("len", point(7, 1)).Binding.Kind)
	require.Equal(t, basetypes.LexicalVariable, query.Lookup("len", point(5, 1)).Binding.Kind)
	parent = class
	b.Snapshot.Regions[0].ScopeID = 1
	b.Snapshot.Redirects[0].TargetScopeID = class
	require.Equal(t, basetypes.LexicalImport, query.Lookup("len", point(7, 1)).Binding.Kind)
	b.Incomplete("incomplete syntax")
	require.False(t, b.Snapshot.Complete)
	require.Equal(t, []string{"incomplete syntax"}, b.Snapshot.Diagnostics)
}

// TestEventsFallbackAndDelayedState checks temporal facts without claiming closure execution order.
func TestEventsFallbackAndDelayedState(t *testing.T) {
	b := NewBuilder(point(1, 1), point(30, 1))
	fn := b.AddScope(1, basetypes.LexicalFunction, point(10, 1), point(20, 1))
	b.Snapshot.Scopes[fn-1].Deferred = true
	end := point(30, 1)
	i := b.AddBinding(basetypes.LexicalBindingFact{Name: "len", ScopeID: 1, Kind: basetypes.LexicalVariable, Declaration: point(3, 1), VisibleFrom: point(1, 1), InitializedAt: &end, FallbackOnUnbound: true})
	b.AddEvent(i, basetypes.LexicalBindingEvent{At: point(4, 1), State: basetypes.LexicalBound, Kind: basetypes.LexicalFunction, Declaration: point(3, 2)})
	b.AddEvent(i, basetypes.LexicalBindingEvent{At: point(8, 1), State: basetypes.LexicalUninitialized})
	query, err := New(b.Snapshot)
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalAbsent, query.Lookup("len", point(2, 1)).State)
	got := query.Lookup("len", point(5, 1))
	require.Equal(t, basetypes.LexicalBound, got.State)
	require.Equal(t, basetypes.LexicalFunction, got.Binding.Kind)
	require.Equal(t, point(3, 2), got.Binding.Declaration)
	got.Binding.Events[0].State = basetypes.LexicalUnknown
	require.Equal(t, basetypes.LexicalBound, query.Lookup("len", point(5, 1)).State)
	require.Equal(t, basetypes.LexicalAbsent, query.Lookup("len", point(9, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, query.Lookup("len", point(11, 1)).State)
	b.Snapshot.Scopes[0].Dynamic = true
	query, err = New(b.Snapshot)
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalUnknown, query.Lookup("missing", point(5, 1)).State)
	require.Equal(t, basetypes.LexicalUnknown, query.Lookup("len", point(5, 1)).State)
}

// TestExtendedValidationRejectsInvalidLookupFacts covers malformed persisted relationships.
func TestExtendedValidationRejectsInvalidLookupFacts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*basetypes.LexicalSnapshot)
	}{
		{"missing lookup parent", func(s *basetypes.LexicalSnapshot) { p := 99; s.Scopes[1].LookupParentID = &p }},
		{"lookup cycle", func(s *basetypes.LexicalSnapshot) { p := 2; s.Scopes[1].LookupParentID = &p }},
		{"missing redirect", func(s *basetypes.LexicalSnapshot) {
			s.Redirects = []basetypes.LexicalRedirectFact{{Name: "len", ScopeID: 2, TargetScopeID: 99}}
		}},
		{"redirect cycle", func(s *basetypes.LexicalSnapshot) {
			s.Redirects = []basetypes.LexicalRedirectFact{{Name: "len", ScopeID: 2, TargetScopeID: 3}}
		}},
		{"duplicate redirect", func(s *basetypes.LexicalSnapshot) {
			r := basetypes.LexicalRedirectFact{Name: "len", ScopeID: 2, TargetScopeID: 1}
			s.Redirects = []basetypes.LexicalRedirectFact{r, r}
		}},
		{"unknown region", func(s *basetypes.LexicalSnapshot) {
			s.Regions = []basetypes.LexicalRegionFact{{Start: point(2, 1), End: point(3, 1), ScopeID: 99}}
		}},
		{"empty region", func(s *basetypes.LexicalSnapshot) {
			s.Regions = []basetypes.LexicalRegionFact{{Start: point(2, 1), End: point(2, 1), ScopeID: 1}}
		}},
		{"event state", func(s *basetypes.LexicalSnapshot) {
			s.Bindings[0].Events = []basetypes.LexicalBindingEvent{{At: point(3, 1), State: "invalid"}}
		}},
		{"event position", func(s *basetypes.LexicalSnapshot) {
			s.Bindings[0].Events = []basetypes.LexicalBindingEvent{{State: basetypes.LexicalBound}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { s := snapshot(); tc.mutate(s); _, err := New(s); require.Error(t, err) })
	}
}
