package valueflow

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCopyObject preserves the snapshot while later source writes stay independent.
func TestCopyObject(t *testing.T) {
	state := New()
	source := Location{ObjectID: "source", OwnerID: "owner", Field: "field"}
	state.Write(source, []Value{{ID: "original"}}, false)
	state.Write(Location{ObjectID: "source", OwnerID: "other", Field: "field"}, []Value{{ID: "foreign"}}, false)
	state.CopyObject("source", "copy", "owner")
	state.Write(source, []Value{{ID: "replacement"}}, false)
	copyLocation := source
	copyLocation.ObjectID = "copy"
	if got := state.Read(copyLocation); !reflect.DeepEqual(got, []Value{{ID: "original"}}) {
		t.Fatalf("copied values=%+v", got)
	}
	copyLocation.OwnerID = "other"
	if got := state.Read(copyLocation); len(got) != 0 {
		t.Fatalf("copied foreign owner=%+v", got)
	}
}

// TestCopyConditionalObjects snapshots all actual alternatives without retaining source aliases.
func TestCopyConditionalObjects(t *testing.T) {
	state := New()
	left := Location{ObjectID: "left", OwnerID: "owner", Field: "field"}
	right := left
	right.ObjectID = "right"
	state.Write(left, []Value{{ID: "original-left"}}, false)
	state.Write(right, []Value{{ID: "original-right"}}, false)
	state.JoinObjects("owner", "left", "right")
	state.CopyObject("left", "snapshot", "owner")
	state.Write(left, []Value{{ID: "later-left"}}, false)
	state.Write(right, []Value{{ID: "later-right"}}, false)
	snapshot := left
	snapshot.ObjectID = "snapshot"
	want := []Value{{ID: "original-left", Candidate: true}, {ID: "original-right", Candidate: true}}
	if got := state.Read(snapshot); !reflect.DeepEqual(got, want) {
		t.Fatalf("conditional snapshot=%+v, want %+v", got, want)
	}
	if got := state.PossibleObjects("owner", "snapshot"); len(got) != 0 {
		t.Fatalf("snapshot aliases=%+v", got)
	}
}

// TestStateLocations verifies exact, unknown and potentially aliased reaching definitions.
func TestStateLocations(t *testing.T) {
	location := Location{ObjectID: "object", OwnerID: "owner", Key: basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: ""}}
	for _, test := range []struct {
		name string
		read Location
		weak bool
		want []Value
	}{
		{"same", location, false, []Value{{ID: "value"}}},
		{"weak", location, true, []Value{{ID: "value", Candidate: true}}},
		{"other object", Location{ObjectID: "other", OwnerID: "owner", Key: location.Key}, false, []Value{}},
		{"other owner", Location{ObjectID: "object", OwnerID: "other", Key: location.Key}, false, []Value{}},
		{"other key", Location{ObjectID: "object", OwnerID: "owner", Key: basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: "other"}}, false, []Value{}},
		{"unknown key", Location{ObjectID: "object", OwnerID: "owner"}, false, []Value{{ID: "value", Candidate: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := New()
			state.Write(location, []Value{{ID: "value"}}, test.weak)
			if got := state.Read(test.read); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got=%+v want=%+v", got, test.want)
			}
		})
	}
	state := New()
	left := Location{ObjectID: "left", OwnerID: "owner", Field: "value", AliasGroup: "parameters"}
	right := left
	right.ObjectID = "right"
	state.Write(left, []Value{{ID: "input"}}, false)
	if got := state.Read(right); !reflect.DeepEqual(got, []Value{{ID: "input", Candidate: true}}) {
		t.Fatal(got)
	}
	right.Field = "other"
	if got := state.Read(right); len(got) != 0 {
		t.Fatal(got)
	}
}

// TestStateUpdates verifies strong kills, weak merges, sorting and ownership isolation.
func TestStateUpdates(t *testing.T) {
	state := New()
	location := Location{ObjectID: "object", OwnerID: "owner", Field: "field"}
	values := []Value{{ID: "z"}, {ID: "a"}, {ID: "z"}, {}}
	state.Write(location, values, false)
	values[0].ID = "mutated"
	want := []Value{{ID: "a"}, {ID: "z"}}
	if got := state.Read(location); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	state.Write(location, []Value{{ID: "b"}}, true)
	if got := state.Read(location); !reflect.DeepEqual(got, []Value{{ID: "a", Candidate: true}, {ID: "b", Candidate: true}, {ID: "z", Candidate: true}}) {
		t.Fatal(got)
	}
	state.Write(location, nil, false)
	if len(state.Read(location)) != 0 || state.Truncated() {
		t.Fatal("strong empty write did not kill")
	}
	state.Write(Location{ObjectID: "object", OwnerID: "owner"}, []Value{{ID: "unknown"}}, false)
	if got := state.Read(Location{ObjectID: "object", OwnerID: "owner", Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "1"}}); !reflect.DeepEqual(got, []Value{{ID: "unknown", Candidate: true}}) {
		t.Fatal(got)
	}
}

// TestSummarizeCandidate preserves state unless an exact, untruncated candidate summary exists.
func TestSummarizeCandidate(t *testing.T) {
	location := Location{ObjectID: "object", OwnerID: "owner", Field: basetypes.ContentStorageField}
	for _, test := range []struct {
		name      string
		location  Location
		summary   string
		truncated bool
		aliases   bool
		want      bool
	}{
		{name: "exact candidate", location: location, summary: "new", want: true},
		{name: "missing candidate", location: location, summary: "missing"},
		{name: "empty candidate", location: location},
		{name: "may alias", location: Location{ObjectID: "object", OwnerID: "owner", Field: basetypes.ContentStorageField, AliasGroup: "unknown"}, summary: "new"},
		{name: "joined objects", location: location, summary: "new", aliases: true},
		{name: "unknown location", location: Location{ObjectID: "object", OwnerID: "owner"}, summary: "new"},
		{name: "keyed location", location: Location{ObjectID: "object", OwnerID: "owner", Field: basetypes.ContentStorageField, Key: basetypes.ValueKey{Kind: basetypes.ValueKeyString, Value: "key"}}, summary: "new"},
		{name: "truncated state", location: location, summary: "new", truncated: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := New()
			state.Write(test.location, []Value{{ID: "old"}}, false)
			state.Write(test.location, []Value{{ID: "new"}}, true)
			if test.aliases {
				state.JoinObjects("owner", "object", "other")
			}
			state.truncated = test.truncated
			before := state.Read(test.location)
			if got := state.SummarizeCandidate(test.location, test.summary); got != test.want {
				t.Fatalf("summarized=%t, want %t", got, test.want)
			}
			if !test.want && !reflect.DeepEqual(state.Read(test.location), before) {
				t.Fatal("rejected summary changed reaching definitions")
			}
			if test.want && !reflect.DeepEqual(state.Read(test.location), []Value{{ID: "new", Candidate: true}}) {
				t.Fatalf("unexpected candidate summary: %+v", state.Read(test.location))
			}
		})
	}
}

// TestStateLimits rejects invalid limits and exposes every bounded expansion failure.
func TestStateLimits(t *testing.T) {
	if _, err := NewBounded(Limits{}); err == nil {
		t.Fatal("invalid limits accepted")
	}
	for _, test := range []struct {
		name   string
		limits Limits
		writes []Location
		values []Value
		read   Location
	}{
		{"states", Limits{1, 2, 2, 2}, []Location{{ObjectID: "a", OwnerID: "o", Field: "f"}, {ObjectID: "b", OwnerID: "o", Field: "f"}}, nil, Location{}},
		{"locations", Limits{3, 1, 2, 2}, []Location{{ObjectID: "a", OwnerID: "o", Field: "f"}, {ObjectID: "a", OwnerID: "o", Field: "g"}}, nil, Location{}},
		{"path", Limits{3, 3, 2, 1}, []Location{{ObjectID: "a", OwnerID: "o", Field: "f.g"}}, nil, Location{}},
		{"identity", Limits{3, 3, 2, 2}, []Location{{OwnerID: "o"}}, nil, Location{}},
		{"values", Limits{3, 3, 1, 2}, []Location{{ObjectID: "a", OwnerID: "o", Field: "f"}}, []Value{{ID: "a"}, {ID: "b"}}, Location{}},
		{"read merge", Limits{3, 3, 1, 2}, []Location{{ObjectID: "a", OwnerID: "o", Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "1"}}, {ObjectID: "a", OwnerID: "o", Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "2"}}}, []Value{{ID: "a"}}, Location{ObjectID: "a", OwnerID: "o"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			state, err := NewBounded(test.limits)
			if err != nil {
				t.Fatal(err)
			}
			for _, location := range test.writes {
				values := test.values
				if test.name == "read merge" {
					values = []Value{{ID: location.Key.Value}}
				}
				state.Write(location, values, false)
			}
			state.Read(test.read)
			if !state.Truncated() {
				t.Fatal("bound not exposed")
			}
		})
	}
}
