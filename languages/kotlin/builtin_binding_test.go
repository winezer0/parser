package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestBareBuiltinHomonymRemainsDeferred preserves cross-file binding opportunities.
func TestBareBuiltinHomonymRemainsDeferred(t *testing.T) {
	p := NewKotlinExtractor()
	t.Cleanup(func() {
		if err := p.Close(); err != nil {
			t.Error(err)
		}
	})
	r, err := p.Extract("Caller.kt", []byte("fun Caller() { run() }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range r.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			if !basetypes.IsUnresolvedTarget(edge.To) {
				t.Fatalf("premature target: %s", edge.To)
			}
			return
		}
	}
	t.Fatalf("missing call: %#v", r)
}
