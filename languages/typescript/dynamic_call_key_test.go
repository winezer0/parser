package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestTSDynamicCallIdentifierKeyRemainsUnknown checks a runtime property key.
func TestTSDynamicCallIdentifierKeyRemainsUnknown(t *testing.T) {
	src := []byte("function run(api: Record<string, () => void>, key: string) { api[key](); api['fixed'](); }")
	result, err := NewTypeScriptExtractor().Extract("dynamic.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]basetypes.DynamicKeyKind{"key": basetypes.DynamicKeyUnknown, "fixed": basetypes.DynamicKeyLiteral}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if expected, ok := want[fact.Key]; ok {
			if fact.KeyKind != expected {
				t.Errorf("key %q kind=%q, want %q", fact.Key, fact.KeyKind, expected)
			}
			delete(want, fact.Key)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing dynamic calls=%v", want)
	}
}
