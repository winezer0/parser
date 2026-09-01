package basetypes

import (
	"reflect"
	"testing"
)

func TestNormalizeVias(t *testing.T) {
	got := NormalizeVias([]string{" spring.di ", "grpc.stub", "", "grpc.stub", "   "})
	want := []string{"grpc.stub", "spring.di"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeVias() = %#v, want %#v", got, want)
	}
	if got := NormalizeVias([]string{" ", ""}); got != nil {
		t.Fatalf("NormalizeVias(empty) = %#v, want nil", got)
	}
}

func TestMergeViasIsStableAndDoesNotMutateInputs(t *testing.T) {
	left := []string{"b", "a"}
	right := []string{"c", "a"}
	got := MergeVias(left, right)
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MergeVias() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(left, []string{"b", "a"}) || !reflect.DeepEqual(right, []string{"c", "a"}) {
		t.Fatalf("MergeVias mutated inputs: left=%#v right=%#v", left, right)
	}
	got[0] = "changed"
	if left[0] == "changed" || right[0] == "changed" {
		t.Fatal("MergeVias returned a slice sharing input storage")
	}
}
