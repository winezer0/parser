package basetypes

import (
	"reflect"
	"strings"
	"testing"
)

// checkCanonicalEquivalent compares validation with the previous decode/encode contract.
func checkCanonicalEquivalent(t *testing.T, id string) {
	t.Helper()
	want, err := decodeToNodeID(id)
	if err != nil || want.encodeToNode() != id {
		want = ToNode{}
	}
	if got := ToNodeFromID(id); !reflect.DeepEqual(got, want) {
		t.Fatalf("identity %q: got %#v, want %#v", id, got, want)
	}
}

// TestCanonicalValidationEquivalent covers canonical identities and malformed mutations concurrently.
func TestCanonicalValidationEquivalent(t *testing.T) {
	for _, test := range normalizeEndpointCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			checkCanonicalEquivalent(t, test.id)
			for i := 0; i < len(test.id); i++ {
				checkCanonicalEquivalent(t, test.id[:i])
				for _, replacement := range []byte{'%', '[', ']', ':', 0, 0xff, '0'} {
					checkCanonicalEquivalent(t, test.id[:i]+string(replacement)+test.id[i+1:])
				}
			}
		})
	}
}

// TestCanonicalWriterBoundaries covers escaped chunks, empty chunks and mismatched delimiters.
func TestCanonicalWriterBoundaries(t *testing.T) {
	for _, name := range []string{"", "plain", "%[]", "::[x]", "中文", string([]byte{0xff}), strings.Repeat("x", 4096)} {
		target := ToNode{IsResolved: true, NodeKind: KindFunction, Name: name, FilePath: name, StartLine: -2, StartCol: 0,
			QualName: name, PkgName: name, ScopeID: name, Language: name, Version: name}
		id := target.InitToNodeID()
		checkCanonicalEquivalent(t, id)
		checkCanonicalEquivalent(t, id+"x")
		checkCanonicalEquivalent(t, strings.Replace(id, "]", "x", 1))
	}
}

// FuzzCanonicalValidationEquivalent preserves the prior predicate for arbitrary byte strings.
func FuzzCanonicalValidationEquivalent(f *testing.F) {
	for _, test := range normalizeEndpointCases() {
		f.Add(test.id)
	}
	f.Fuzz(func(t *testing.T, id string) { checkCanonicalEquivalent(t, id) })
}
