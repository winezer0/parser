package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressIgnoresRouteText checks that comments and strings are not routes.
func TestTSExpressIgnoresRouteText(t *testing.T) {
	src := []byte(`import express from 'express';
const app = express();
// app.get('/comment', handler);
const example = "app.get('/string', handler)";
app.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("express-evidence.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			path, _ := node.Meta[basetypes.MetaPath].(string)
			seen[path] = true
		}
	}
	if len(seen) != 1 || !seen["/real"] {
		t.Fatalf("Express routes from executable syntax = %v", seen)
	}
}
