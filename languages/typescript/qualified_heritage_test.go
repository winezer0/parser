package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeScriptQualifiedHeritageDoesNotBorrowLocalName keeps import qualifiers.
func TestTypeScriptQualifiedHeritageDoesNotBorrowLocalName(t *testing.T) {
	src := []byte(`import * as ext from "./external";
interface Base { local: string }
interface Derived extends ext.Base { value: string }
`)
	result, err := NewTypeScriptExtractor().Extract("types.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	baseID := findInterfaceNodeID(result, "Base")
	derivedID := findInterfaceNodeID(result, "Derived")
	if baseID == "" || derivedID == "" {
		t.Fatal("missing interface nodes")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeExtends || edge.From != derivedID {
			continue
		}
		if edge.To == baseID {
			t.Fatal("qualified ext.Base borrowed local Base")
		}
		if !strings.Contains(edge.To, "ext.Base") {
			t.Fatalf("qualified target lost: %q", edge.To)
		}
		return
	}
	t.Fatal("missing extends edge")
}
