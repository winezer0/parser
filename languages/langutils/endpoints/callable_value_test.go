package endpoints

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCallableValueAt verifies exact syntax identity and canonical closure precedence.
func TestCallableValueAt(t *testing.T) {
	function := &basetypes.Node{ID: "function", Kind: basetypes.KindFunction, FilePath: "f.ts", StartLine: 2, StartCol: 4}
	closure := &basetypes.Node{ID: "closure", Kind: basetypes.KindClosure, FilePath: "f.ts", StartLine: 2, StartCol: 4}
	for _, test := range []struct {
		name  string
		nodes []*basetypes.Node
		want  []string
	}{
		{name: "missing"},
		{name: "function", nodes: []*basetypes.Node{function}, want: []string{"function"}},
		{name: "closure first", nodes: []*basetypes.Node{closure, function}, want: []string{"closure"}},
		{name: "closure last", nodes: []*basetypes.Node{function, closure}, want: []string{"closure"}},
		{name: "ambiguous closures", nodes: []*basetypes.Node{closure, {ID: "other", Kind: basetypes.KindClosure, FilePath: "f.ts", StartLine: 2, StartCol: 4}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{Nodes: test.nodes}
			got := CallableValueAt(result, "f.ts", basetypes.LexicalPosition{Line: 2, Column: 4})
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("callable = %v, want %v", got, test.want)
			}
			if got := CallableValueAt(result, "other.ts", basetypes.LexicalPosition{Line: 2, Column: 4}); got != nil {
				t.Fatalf("unrelated file matched %v", got)
			}
		})
	}
}
