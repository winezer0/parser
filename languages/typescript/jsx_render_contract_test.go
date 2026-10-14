package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeScriptJSXRenderOwnership checks component render facts on TSX callables.
func TestTypeScriptJSXRenderOwnership(t *testing.T) {
	src := []byte(`function Page() {
  return <div><Header /><UI.Button /><span /></div>;
}

`)
	result, err := NewTypeScriptExtractor().Extract("page.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"Header": false, "UI.Button": false}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeRendersChild {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name != "Page" || edge.Line != 2 {
			t.Fatalf("wrong render owner or line: %#v", edge)
		}
		name := basetypes.ToNodeFromID(edge.To).Name
		if _, ok := want[name]; !ok {
			t.Fatalf("unexpected rendered child %q", name)
		}
		if want[name] {
			t.Fatalf("duplicate rendered child %q", name)
		}
		want[name] = true
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("missing rendered child %q", name)
		}
	}
}
