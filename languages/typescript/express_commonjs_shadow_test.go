package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSExpressRequireFactoryShadowing checks the actual CommonJS loader binding.
func TestTSExpressRequireFactoryShadowing(t *testing.T) {
	src := []byte(`function fake(require: (name: string) => any) {
  const app = require('express')();
  app.get('/fake', handler);
}
const real = require('express')();
real.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("express-require.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasRouteEvent(result, basetypes.FrameworkExpress, "/fake") {
		t.Fatal("shadowed require produced an Express route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkExpress, "/real") {
		t.Fatal("unshadowed CommonJS Express route missing")
	}
}
