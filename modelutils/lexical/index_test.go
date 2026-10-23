package lexical

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// point constructs test positions in the public coordinate convention.
func point(line, column int) basetypes.LexicalPosition {
	return basetypes.LexicalPosition{Line: line, Column: column}
}

// snapshot creates isolated facts for boundary, validation, and codec tests.
func snapshot() *basetypes.LexicalSnapshot {
	at := point(3, 1)
	return &basetypes.LexicalSnapshot{Version: basetypes.LexicalVersion, Complete: true, Scopes: []basetypes.LexicalScopeFact{
		{ID: 1, Kind: basetypes.LexicalFile, Start: point(1, 1), End: point(20, 1)},
		{ID: 2, ParentID: 1, Kind: basetypes.LexicalFunction, Start: point(2, 1), End: point(15, 1)},
		{ID: 3, ParentID: 2, Kind: basetypes.LexicalBlock, Start: point(6, 1), End: point(8, 1)},
		{ID: 4, ParentID: 2, Kind: basetypes.LexicalBlock, Start: point(10, 1), End: point(12, 1)},
	}, Bindings: []basetypes.LexicalBindingFact{{Name: "len", ScopeID: 2, Kind: basetypes.LexicalVariable, Declaration: point(3, 1), VisibleFrom: at, InitializedAt: &at}}}
}

// TestLookupSeparatesVisibilityAndInitialization tests nearest binding and half-open ranges.
func TestLookupSeparatesVisibilityAndInitialization(t *testing.T) {
	facts := snapshot()
	initialized, callable := point(7, 1), point(7, 2)
	facts.Bindings = append(facts.Bindings, basetypes.LexicalBindingFact{Name: "len", ScopeID: 3, Kind: basetypes.LexicalVariable, Declaration: point(6, 2), VisibleFrom: point(6, 2), InitializedAt: &initialized, CallableAt: &callable})
	index, err := New(facts)
	require.NoError(t, err)
	for _, tc := range []struct {
		name  string
		at    basetypes.LexicalPosition
		state string
		scope int
	}{
		{"before outer", point(2, 5), basetypes.LexicalAbsent, 0},
		{"outer start", point(3, 1), basetypes.LexicalBound, 2},
		{"before inner", point(6, 1), basetypes.LexicalBound, 2},
		{"TDZ", point(6, 3), basetypes.LexicalUninitialized, 3},
		{"initialized", point(7, 1), basetypes.LexicalBound, 3},
		{"block end", point(8, 1), basetypes.LexicalBound, 2},
		{"sibling", point(10, 2), basetypes.LexicalBound, 2},
		{"outside function", point(15, 1), basetypes.LexicalAbsent, 0},
		{"outside file", point(20, 1), basetypes.LexicalUnknown, 0},
		{"unknown coordinate", point(0, 0), basetypes.LexicalUnknown, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := index.Lookup("len", tc.at)
			require.Equal(t, tc.state, got.State)
			require.Equal(t, tc.scope, got.Binding.ScopeID)
		})
	}
	facts.Bindings[0].Name = "changed"
	initialized.Line = 19
	require.Equal(t, basetypes.LexicalBound, index.Lookup("len", point(7, 1)).State)
	got := index.Lookup("len", point(7, 1))
	got.Binding.InitializedAt.Line = 19
	got.Binding.CallableAt.Line = 19
	require.Equal(t, 7, index.Lookup("len", point(7, 1)).Binding.CallableAt.Line)
	require.Equal(t, basetypes.LexicalUnknown, index.Lookup("", point(5, 1)).State)
	var missing *Index
	require.Equal(t, basetypes.LexicalUnknown, missing.Lookup("len", point(3, 1)).State)
}

// TestUnknownFactsNeverProveAbsence distinguishes missing, incomplete, and unknown-initialization facts.
func TestUnknownFactsNeverProveAbsence(t *testing.T) {
	index, err := New(nil)
	require.NoError(t, err)
	require.Nil(t, index)
	facts := snapshot()
	facts.Complete = false
	index, err = New(facts)
	require.NoError(t, err)
	require.Equal(t, basetypes.LexicalUnknown, index.Lookup("len", point(5, 1)).State)
	facts.Complete = true
	facts.Bindings[0].InitializedAt = nil
	index, err = New(facts)
	require.NoError(t, err)
	got := index.Lookup("len", point(5, 1))
	require.Equal(t, basetypes.LexicalUnknown, got.State)
	require.Equal(t, "len", got.Binding.Name)
}

// TestInvalidSnapshotsRejectMalformedParentAndBindingFacts covers corrupt persisted contracts.
func TestInvalidSnapshotsRejectMalformedParentAndBindingFacts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*basetypes.LexicalSnapshot)
	}{
		{"version", func(s *basetypes.LexicalSnapshot) { s.Version++ }},
		{"missing root", func(s *basetypes.LexicalSnapshot) { s.Scopes = nil }},
		{"duplicate", func(s *basetypes.LexicalSnapshot) { s.Scopes = append(s.Scopes, s.Scopes[0]) }},
		{"unknown range", func(s *basetypes.LexicalSnapshot) { s.Scopes[0].Start = point(0, 0) }},
		{"empty range", func(s *basetypes.LexicalSnapshot) { s.Scopes[0].End = s.Scopes[0].Start }},
		{"missing parent", func(s *basetypes.LexicalSnapshot) { s.Scopes[1].ParentID = 42 }},
		{"escaping parent", func(s *basetypes.LexicalSnapshot) { s.Scopes[1].End = point(21, 1) }},
		{"cycle", func(s *basetypes.LexicalSnapshot) { s.Scopes[1].ParentID = 2 }},
		{"extra root", func(s *basetypes.LexicalSnapshot) { s.Scopes[1].ParentID = 0 }},
		{"overlapping siblings", func(s *basetypes.LexicalSnapshot) { s.Scopes[3].Start = point(7, 1) }},
		{"binding scope", func(s *basetypes.LexicalSnapshot) { s.Bindings[0].ScopeID = 42 }},
		{"binding name", func(s *basetypes.LexicalSnapshot) { s.Bindings[0].Name = "" }},
		{"binding range", func(s *basetypes.LexicalSnapshot) { s.Bindings[0].VisibleFrom = point(1, 1) }},
		{"initialization", func(s *basetypes.LexicalSnapshot) { at := point(0, 0); s.Bindings[0].InitializedAt = &at }},
		{"callable", func(s *basetypes.LexicalSnapshot) { at := point(0, 0); s.Bindings[0].CallableAt = &at }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := snapshot()
			tc.change(facts)
			_, err := New(facts)
			require.Error(t, err)
			_, err = Encode(facts)
			require.Error(t, err)
		})
	}
}

// TestSnapshotCodecUsesImmutableFileMetadata tests extraction and persistence adapters.
func TestSnapshotCodecUsesImmutableFileMetadata(t *testing.T) {
	file := &basetypes.Node{Kind: basetypes.KindFile, FilePath: "caller.go"}
	facts := snapshot()
	facts.Bindings[0].ScopeID = 1
	result := &basetypes.ExtractionResult{LexicalSnapshot: facts}
	require.NoError(t, Prepare(result))
	require.NotNil(t, result.LexicalIndex)
	require.NoError(t, Persist(result, file))
	before := file.Meta[basetypes.MetaLexicalSnapshot]
	index, err := Decode(file)
	require.NoError(t, err)
	facts.Bindings[0].Name = "changed"
	require.Equal(t, before, file.Meta[basetypes.MetaLexicalSnapshot])
	bindings, complete := index.FileBindings()
	require.True(t, complete)
	require.Equal(t, "len", bindings[0].Name)
	bindings[0].InitializedAt.Line = 19
	again, _ := index.FileBindings()
	require.Equal(t, 3, again[0].InitializedAt.Line)
	_, complete = (*Index)(nil).FileBindings()
	require.False(t, complete)
	for _, value := range []any{42, "", "{", `{"version":100}`, `{"unknown_contract_field":true}`, `{} {}`} {
		file.Meta[basetypes.MetaLexicalSnapshot] = value
		_, err = Decode(file)
		require.ErrorContains(t, err, "caller.go")
	}
	index, err = Decode(nil)
	require.NoError(t, err)
	require.Nil(t, index)
	index, err = Decode(&basetypes.Node{})
	require.NoError(t, err)
	require.Nil(t, index)
	wire, err := Encode(nil)
	require.NoError(t, err)
	require.Empty(t, wire)
	require.NoError(t, Persist(&basetypes.ExtractionResult{}, nil))
	require.Error(t, Persist(nil, file))
	require.Error(t, Persist(result, nil))
	require.Error(t, Prepare(nil))
	result.LexicalSnapshot.Version++
	require.Error(t, Prepare(result))
	require.ErrorContains(t, Persist(result, file), "caller.go")
}
