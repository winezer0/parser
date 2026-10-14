package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressExportRequiresExecutableStatement rejects source-text exports.
func TestTSExpressExportRequiresExecutableStatement(t *testing.T) {
	src := []byte(`const router = express.Router();
// export default router;
const text = "module.exports = router";
router.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("express-export-evidence.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress && node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationExport {
			t.Fatalf("comment or string produced export fact: %#v", node.Meta)
		}
	}
}

// TestTSExpressFunctionExportIsNotRouterAlias rejects a callable export.
func TestTSExpressFunctionExportIsNotRouterAlias(t *testing.T) {
	src := []byte(`import express from 'express';
const router = express.Router();
router.get('/items', handler);
module.exports = function() { return router; };`)
	result, err := NewTypeScriptExtractor().Extract("function-export.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress && node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationExport {
			t.Fatalf("function export claimed router alias: %v", node.Meta)
		}
	}
}
