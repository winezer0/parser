package endpoints

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestNestedCallableColumns keeps registration calls outside the literal's source span.
func TestNestedCallableColumns(t *testing.T) {
	request := NestedCallableRewrite{OwnerID: "outer", Callable: &basetypes.Node{ID: "closure", StartLine: 3, StartCol: 24, EndLine: 3, EndCol: 60}}
	for _, test := range []struct {
		name   string
		col    int
		inside bool
	}{{"registration", 2, false}, {"body", 40, true}, {"following", 65, false}, {"unknown column", 0, true}} {
		t.Run(test.name, func(t *testing.T) {
			edge := &basetypes.Edge{From: "outer", Kind: basetypes.EdgeCalls, Line: 3, SourceCol: test.col}
			if got := isNestedCallableEdge(edge, request); got != test.inside {
				t.Fatalf("inside=%v, want %v", got, test.inside)
			}
		})
	}
}
