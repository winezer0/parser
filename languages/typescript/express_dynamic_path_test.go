package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressDynamicTemplateDoesNotCreateStaticContract keeps unknown paths unresolved.
func TestTSExpressDynamicTemplateDoesNotCreateStaticContract(t *testing.T) {
	src := []byte("const app = express();\nfunction register(id: string) {\n  app.get(`/users/${id}`, handler);\n  app.get(`/static`, handler);\n}")
	result, err := NewTypeScriptExtractor().Extract("express-dynamic.ts", src, nil)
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
	if len(routes) != 1 || !routes["/static"] {
		t.Fatalf("static Express routes=%v", routes)
	}
}
