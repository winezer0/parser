package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// javaAccessReadID selects one actual field read at its source position.
func javaAccessReadID(t *testing.T, result *basetypes.ExtractionResult, line int, field string) string {
	t.Helper()
	var selected string
	for _, node := range result.Nodes {
		if node.StartLine != line || node.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead || node.Meta[basetypes.MetaFieldPath] != field {
			continue
		}
		if selected != "" {
			t.Fatalf("duplicate field read at line %d", line)
		}
		selected = node.ID
	}
	if selected == "" {
		t.Fatalf("missing field read at line %d", line)
	}
	return selected
}
