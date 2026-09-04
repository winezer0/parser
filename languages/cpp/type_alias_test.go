package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractTypeAliasEmitsAliasTarget(t *testing.T) {
	result, err := NewCppExtractor().Extract("alias.cpp", []byte("using UserID = unsigned long;\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeAliases {
			continue
		}
		if basetypes.ToNodeFromID(edge.From).Name == "UserID" && basetypes.ToNodeFromID(edge.To).Name == "unsigned long" {
			return
		}
	}
	t.Fatalf("expected UserID aliases unsigned long; edges=%#v", result.Edges)
}
