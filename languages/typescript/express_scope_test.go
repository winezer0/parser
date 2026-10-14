package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressReceiverShadowing keeps unrelated local objects out of routes.
func TestTSExpressReceiverShadowing(t *testing.T) {
	src := []byte(`const app = express();
function fake(app: any) { app.get('/fake', handler); }
app.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("express-shadow.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	routes := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			path, _ := node.Meta[basetypes.MetaPath].(string)
			routes[path] = true
		}
	}
	if len(routes) != 1 || !routes["/real"] {
		t.Fatalf("Express routes = %v", routes)
	}
}
