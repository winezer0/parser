package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSEscapedRouteLiteralsStayUnconfirmed checks paths needing string decoding.
func TestTSEscapedRouteLiteralsStayUnconfirmed(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
function handler() {}
app.get('/us\u0065rs', handler);
app.get('/visible', handler);`)
	result, err := NewTypeScriptExtractor().Extract("escaped-route.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		count++
		if node.Meta[basetypes.MetaPath] != "/visible" {
			t.Fatalf("escaped path treated as confirmed: %#v", node.Meta)
		}
	}
	if count != 1 {
		t.Fatalf("confirmed routes = %d, want 1", count)
	}
}
