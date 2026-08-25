package basetypes

import "testing"

func TestValidNodeKindIncludesCurrentKinds(t *testing.T) {
	for _, kind := range []NodeKind{KindLocal, KindString, KindGenericParam} {
		if !ValidNodeKind(kind) {
			t.Errorf("ValidNodeKind(%q) = false", kind)
		}
	}
}
