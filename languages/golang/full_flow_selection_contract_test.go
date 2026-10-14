package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/callable"
)

// TestGoFullFlowCandidateIdentity accepts canonical identities without admitting unrelated functions.
func TestGoFullFlowCandidateIdentity(t *testing.T) {
	node := &basetypes.Node{ID: "source-id", Kind: basetypes.KindFunction, Name: "run", FilePath: "main.go", StartLine: 2}
	identity := callable.CallableIdentity(node)
	if identity == "" {
		t.Fatal("missing callable identity")
	}
	for _, tc := range []struct {
		candidates map[string]bool
		want       bool
	}{
		{nil, false}, {map[string]bool{}, false},
		{map[string]bool{"different": true}, false},
		{map[string]bool{node.ID: true}, true},
		{map[string]bool{identity: true}, true},
	} {
		if got := goFullFlowCandidateSelected(node, tc.candidates); got != tc.want {
			t.Fatalf("selection=%t want=%t candidates=%v", got, tc.want, tc.candidates)
		}
	}
	if goFullFlowCandidateSelected(nil, map[string]bool{identity: true}) {
		t.Fatal("nil callable selected")
	}
}
