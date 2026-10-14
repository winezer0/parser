package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressMountRequiresExecutableCall rejects comment and shadowed mounts.
func TestTSExpressMountRequiresExecutableCall(t *testing.T) {
	src := []byte(`const app = express();
const router = express.Router();
// app.use('/comment', router);
function fake(app: any) { app.use('/shadow', router); }
app.use('/real', router);`)
	result, err := NewTypeScriptExtractor().Extract("express-mount-evidence.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress && node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationMount {
			path, _ := node.Meta[basetypes.MetaPath].(string)
			paths[path] = true
		}
	}
	if len(paths) != 1 || !paths["/real"] {
		t.Fatalf("Express mount paths = %v", paths)
	}
}
