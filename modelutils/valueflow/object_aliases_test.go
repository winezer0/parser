package valueflow

import (
	"reflect"
	"testing"
)

// TestObjectAliasComponents checks transitive joins, exact selectors and owner isolation.
func TestObjectAliasComponents(t *testing.T) {
	state := New()
	state.Write(Location{OwnerID: "owner", ObjectID: "first", Field: "value"}, []Value{{ID: "input"}}, false)
	state.JoinObjects("owner", "first", "second")
	state.JoinObjects("owner", "second", "third")
	for _, test := range []struct {
		name     string
		location Location
		want     []Value
	}{
		{"transitive", Location{OwnerID: "owner", ObjectID: "third", Field: "value"}, []Value{{ID: "input", Candidate: true}}},
		{"original", Location{OwnerID: "owner", ObjectID: "first", Field: "value"}, []Value{{ID: "input", Candidate: true}}},
		{"different field", Location{OwnerID: "owner", ObjectID: "third", Field: "other"}, nil},
		{"different owner", Location{OwnerID: "foreign", ObjectID: "third", Field: "value"}, nil},
		{"independent object", Location{OwnerID: "owner", ObjectID: "fourth", Field: "value"}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := state.Read(test.location); !reflect.DeepEqual(got, test.want) && !(len(got) == 0 && len(test.want) == 0) {
				t.Fatalf("read=%+v want=%+v", got, test.want)
			}
		})
	}
	cloned := state.Clone()
	cloned.JoinObjects("owner", "third", "fourth")
	objects := state.PossibleObjects("owner", "first")
	if !reflect.DeepEqual(objects, []string{"first", "second", "third"}) {
		t.Fatalf("original aliases mutated by clone: %v", objects)
	}
	objects[0] = "changed"
	if state.PossibleObjects("owner", "first")[0] != "first" {
		t.Fatal("alias snapshot retained caller slice")
	}
	state.Write(Location{OwnerID: "owner", ObjectID: "first", Field: "value"}, []Value{{ID: "safe"}}, false)
	if got := state.Read(Location{OwnerID: "owner", ObjectID: "second", Field: "value"}); !reflect.DeepEqual(got, []Value{{ID: "input", Candidate: true}, {ID: "safe", Candidate: true}}) {
		t.Fatalf("may-alias write killed possible definition: %+v", got)
	}
}

// TestObjectAliasBounds makes every rejected expansion explicit rather than silently dropping it.
func TestObjectAliasBounds(t *testing.T) {
	for _, limits := range []Limits{{MaxStates: 1, MaxLocations: 2, MaxValues: 4, MaxPathDepth: 2}, {MaxStates: 4, MaxLocations: 2, MaxValues: 1, MaxPathDepth: 2}} {
		state, err := NewBounded(limits)
		if err != nil {
			t.Fatal(err)
		}
		state.JoinObjects("", "first", "second")
		state.JoinObjects("owner", "", "second")
		state.JoinObjects("owner", "first", "")
		state.JoinObjects("owner", "first", "first")
		if state.Truncated() {
			t.Fatal("empty or identical join consumed budget")
		}
		state.JoinObjects("owner", "first", "second")
		if !state.Truncated() || len(state.PossibleObjects("owner", "first")) != 0 {
			t.Fatal("rejected alias expansion was not reported")
		}
	}
}
