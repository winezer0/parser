package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSFastifyCommonJSFactoryShadowing rejects an unrelated local alias.
func TestTSFastifyCommonJSFactoryShadowing(t *testing.T) {
	src := []byte(`const create = require('fastify');
function fake(create: () => any) {
  const app = create();
  app.get('/fake', handler);
}
const real = create();
real.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-commonjs.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasRouteEvent(result, basetypes.FrameworkFastify, "/fake") {
		t.Fatal("shadowed CommonJS alias produced a Fastify route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkFastify, "/real") {
		t.Fatal("visible CommonJS factory route missing")
	}
}
