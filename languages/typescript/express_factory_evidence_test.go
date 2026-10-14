package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressFactoryRequiresExecutableDeclaration rejects comment-only proof.
func TestTSExpressFactoryRequiresExecutableDeclaration(t *testing.T) {
	src := []byte(`// const app = express();
const app = { get(_path: string, _handler: unknown) {} };
app.get('/fake', handler);
const real = express();
real.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("express-factory-evidence.ts", src, nil)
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
