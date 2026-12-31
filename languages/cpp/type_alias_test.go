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
		if result.EdgeSourceIdentity(edge).Name == "UserID" && result.EdgeTargetIdentity(edge).Name == "unsigned long" {
			return
		}
	}
	t.Fatalf("expected UserID aliases unsigned long; edges=%#v", result.Edges)
}
