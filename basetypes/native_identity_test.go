package basetypes

import (
	"errors"
	"math"
	"testing"
)

// TestParseNativeID verifies boundary values and rejects alternate spellings.
func TestParseNativeID(t *testing.T) {
	for _, example := range []struct {
		id    string
		value uint64
	}{
		{"0", 0}, {"Z", 35}, {"10", 36}, {"3W5E11264SGSF", math.MaxUint64},
	} {
		t.Run(example.id, func(t *testing.T) {
			got, err := ParseNativeID(example.id)
			if err != nil || got != example.value || encodeNativeID(got) != example.id {
				t.Fatalf("ParseNativeID(%q) = %d, %v", example.id, got, err)
			}
		})
	}
	for _, invalid := range []string{"", "z", "00", "+1", "-1", "A-B", " A", "3W5E11264SGSG", "12345678901234", "０"} {
		t.Run(invalid, func(t *testing.T) {
			if _, err := ParseNativeID(invalid); !errors.Is(err, ErrInvalidNativeID) {
				t.Fatalf("ParseNativeID(%q) error = %v", invalid, err)
			}
		})
	}
}

// TestNativeIdentityID freezes the domain and field encoding across platforms.
func TestNativeIdentityID(t *testing.T) {
	const want = "2K82MGDR701F1"
	got := NativeIdentityID("test", []string{"名", "a:b"}, []string{"", "x"})
	if got != want {
		t.Fatalf("identity = %q, want %q", got, want)
	}
	for _, distinct := range []string{
		NativeIdentityID("other", []string{"名", "a:b"}, []string{"", "x"}),
		NativeIdentityID("test", []string{"名", "a:b", "", "x"}),
		NativeIdentityID("test", []string{"名", "a:b"}, []string{"x", ""}),
		NativeIdentityID("test", []string{"名a", ":b"}, []string{"", "x"}),
	} {
		if distinct == got {
			t.Fatalf("different identity produced %q", got)
		}
	}
}

// TestNativeNodeID checks that resolved and unresolved identity semantics survive the new encoding.
func TestNativeNodeID(t *testing.T) {
	node := Node{Name: "f", Kind: KindFunction, FilePath: "main.go", ScopeID: "first", StartLine: 2}
	target := node.identityToNode()
	original := target.NativeNodeID()
	if _, err := ParseNativeID(original); err != nil {
		t.Fatal(err)
	}
	same := target
	same.ID = "cached legacy identity"
	if same.NativeNodeID() != original || !same.SameNodeIdentity(target) {
		t.Fatal("cached ID affected structured identity")
	}
	distinct := []ToNode{target, target, target}
	distinct[0].ScopeID = "second"
	distinct[1].IsResolved = false
	distinct[2].StartCol = 7
	for _, other := range distinct {
		if other.NativeNodeID() == original || other.SameNodeIdentity(target) {
			t.Fatalf("identity lost a field distinction: %+v", other)
		}
	}
	unresolved := distinct[1]
	explicitUnknown := unresolved
	explicitUnknown.StartCol = -1
	if !unresolved.SameNodeIdentity(explicitUnknown) || unresolved.NativeNodeID() != explicitUnknown.NativeNodeID() {
		t.Fatal("unresolved column normalization changed")
	}
}
