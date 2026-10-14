package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeScriptNestedJSXDoesNotBelongToOuter keeps nested render facts scoped.
func TestTypeScriptNestedJSXDoesNotBelongToOuter(t *testing.T) {
	src := []byte(`function Page() {
  function Inner() { return <Badge />; }
  return <Header />;
}
`)
	result, err := NewTypeScriptExtractor().Extract("page.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	innerRendered := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeRendersChild {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From).Name
		child := basetypes.ToNodeFromID(edge.To).Name
		if owner == "Page" && child == "Badge" {
			t.Fatal("nested Badge borrowed by Page")
		}
		if owner == "Inner" && child == "Badge" {
			innerRendered = true
		}
	}
	if !innerRendered {
		t.Fatal("Inner did not render Badge")
	}
}
