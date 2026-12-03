package valueflow

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestReferenceAlternativesDoNotJoinAllocations checks selection and writes without global alias pollution.
func TestReferenceAlternativesDoNotJoinAllocations(t *testing.T) {
	state := New()
	a := Location{OwnerID: "owner", ObjectID: "a", Field: "F"}
	b := Location{OwnerID: "owner", ObjectID: "b", Field: "F"}
	state.Write(a, []Value{{ID: "first"}}, false)
	state.Write(b, []Value{{ID: "second"}}, false)
	refs := []ObjectReference{{ObjectID: "b"}, {ObjectID: "a"}}
	selected := state.LocationWithAlternatives(Location{OwnerID: "owner", ObjectID: "item", Field: "F"}, refs)
	refs[0].ObjectID = "changed"
	if got := state.Read(selected); !reflect.DeepEqual(got, []Value{{ID: "first", Candidate: true}, {ID: "second", Candidate: true}}) {
		t.Fatalf("selection=%+v", got)
	}
	if got := state.Read(a); !reflect.DeepEqual(got, []Value{{ID: "first"}}) {
		t.Fatalf("read-only selection polluted a=%+v", got)
	}
	state.Write(selected, []Value{{ID: "written"}}, false)
	if got := state.Read(a); !reflect.DeepEqual(got, []Value{{ID: "first", Candidate: true}, {ID: "written", Candidate: true}}) {
		t.Fatalf("weak write to a=%+v", got)
	}
	if got := state.Read(b); !reflect.DeepEqual(got, []Value{{ID: "second", Candidate: true}, {ID: "written", Candidate: true}}) {
		t.Fatalf("weak write to b=%+v", got)
	}
	state.Write(a, []Value{{ID: "strong"}}, false)
	if got := state.Read(a); !reflect.DeepEqual(got, []Value{{ID: "strong"}}) {
		t.Fatalf("later strong write=%+v", got)
	}
	field := Location{OwnerID: "owner", ObjectID: "box", Field: "P"}
	state.BindReference(field, Location{OwnerID: "owner", ObjectID: "a"}, false)
	state.BindReference(field, Location{OwnerID: "owner", ObjectID: "b"}, true)
	if got := state.PossibleObjects("owner", "a"); len(got) != 0 {
		t.Fatalf("reference union aliased a=%v", got)
	}
	if got := state.Read(a); !reflect.DeepEqual(got, []Value{{ID: "strong"}}) {
		t.Fatalf("reference union polluted a=%+v", got)
	}
	clone := state.Clone()
	clone.Write(selected, []Value{{ID: "clone"}}, true)
	if got := state.Read(a); !reflect.DeepEqual(got, []Value{{ID: "strong"}}) {
		t.Fatalf("clone mutated original=%+v", got)
	}
}

// TestReferenceAlternativesPreserveNestedPointers verifies copied and nested selections retain all targets.
func TestReferenceAlternativesPreserveNestedPointers(t *testing.T) {
	state := New()
	selection := state.LocationWithAlternatives(Location{OwnerID: "owner", ObjectID: "item", Field: "P"}, []ObjectReference{{ObjectID: "a"}, {ObjectID: "b"}})
	state.BindReference(selection, Location{OwnerID: "owner", ObjectID: "nested"}, false)
	if got := state.References(selection); !reflect.DeepEqual(got, []ObjectReference{{ObjectID: "nested", Candidate: true}}) {
		t.Fatalf("nested references=%+v", got)
	}
	field := Location{OwnerID: "owner", ObjectID: "box", Field: "P"}
	objects := selection
	objects.Field = ""
	state.BindReference(field, objects, false)
	if got := state.References(field); !reflect.DeepEqual(got, []ObjectReference{{ObjectID: "a", Candidate: true}, {ObjectID: "b", Candidate: true}}) {
		t.Fatalf("stored alternatives=%+v", got)
	}
	state.CopyObject("box", "copy", "owner")
	field.ObjectID = "copy"
	if got := state.References(field); !reflect.DeepEqual(got, []ObjectReference{{ObjectID: "a", Candidate: true}, {ObjectID: "b", Candidate: true}}) {
		t.Fatalf("copied alternatives=%+v", got)
	}
	if len(state.PossibleObjects("owner", "a")) != 0 {
		t.Fatal("copy installed aliases between allocations")
	}
	selection.OwnerID = "other"
	if got := state.References(selection); len(got) != 0 {
		t.Fatalf("cross-owner references=%+v", got)
	}
	for _, name := range []string{"a", "b"} {
		location := Location{OwnerID: "owner", ObjectID: name, Key: basetypes.ValueKey{Kind: basetypes.ValueKeyInteger, Value: "0"}}
		state.BindReference(location, Location{OwnerID: "owner", ObjectID: name + "-element"}, false)
		state.Write(location, []Value{{ID: name + "-value"}}, false)
		state.BindReference(location, Location{OwnerID: "owner", ObjectID: name + "-element"}, false)
		location.Field = "F"
		state.Write(location, []Value{{ID: name + "-field"}}, false)
	}
	container := objects
	container.Field = ""
	if got := state.ElementReferences(container); !reflect.DeepEqual(got, []ObjectReference{{ObjectID: "a-element", Candidate: true}, {ObjectID: "b-element", Candidate: true}}) {
		t.Fatalf("element pointers=%+v", got)
	}
	container.Field = ""
	if !state.CopyElementFields(container, Location{OwnerID: "owner", ObjectID: "value"}) {
		t.Fatal("alternative container fields were not copied")
	}
	if got := state.Read(Location{OwnerID: "owner", ObjectID: "value", Field: "F"}); !reflect.DeepEqual(got, []Value{{ID: "a-field", Candidate: true}, {ID: "b-field", Candidate: true}}) {
		t.Fatalf("copied element fields=%+v", got)
	}
}

// TestReferenceAlternativeBudgetsRetainTruncation checks expansion and aggregate value limits.
func TestReferenceAlternativeBudgetsRetainTruncation(t *testing.T) {
	state, err := NewBounded(Limits{MaxStates: 16, MaxLocations: 4, MaxValues: 2, MaxPathDepth: 4})
	if err != nil {
		t.Fatal(err)
	}
	location := state.LocationWithAlternatives(Location{OwnerID: "owner", ObjectID: "item", Field: "F"}, []ObjectReference{{ObjectID: "c"}, {ObjectID: "b"}, {ObjectID: "a"}})
	if !state.Truncated() || len(location.Alternatives) != 2 || location.Alternatives[0].ObjectID != "a" {
		t.Fatalf("unbounded/noncanonical targets=%+v", location)
	}
	state.Write(location, []Value{{ID: "first"}, {ID: "second"}}, false)
	state.Write(Location{OwnerID: "owner", ObjectID: "a", Field: "F"}, []Value{{ID: "third"}}, false)
	if got := state.Read(location); len(got) != 2 {
		t.Fatalf("aggregate value budget not enforced=%+v", got)
	}
	location.Field = "content"
	if state.SummarizeCandidate(location, "first") {
		t.Fatal("ambiguous object content was pruned")
	}
}
