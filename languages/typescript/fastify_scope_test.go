package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSFastifyFactoryImportShadowing keeps a local factory from proving Fastify routes.
func TestTSFastifyFactoryImportShadowing(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
function build(fastify: () => any) {
  const fake = fastify();
  fake.get('/fake', handler);
}

const real = fastify();
real.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-fastify.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasRouteEvent(result, basetypes.FrameworkFastify, "/fake") {
		t.Fatal("shadowed factory produced a Fastify route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkFastify, "/real") {
		t.Fatal("visible import did not produce a Fastify route")
	}
}

// TestTSFastifyReceiverParameterShadowing rejects a non-Fastify callback parameter.
func TestTSFastifyReceiverParameterShadowing(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
function fake(app: any) { app.get('/fake', handler); }
app.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-receiver.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasRouteEvent(result, basetypes.FrameworkFastify, "/fake") {
		t.Fatal("shadowed receiver produced a Fastify route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkFastify, "/real") {
		t.Fatal("real Fastify receiver route missing")
	}
}

// TestTSFastifyReceiverLocalShadowing rejects an unrelated block binding.
func TestTSFastifyReceiverLocalShadowing(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
function fake() {
  const app = { get(_path: string, _handler: unknown) {} };
  app.get('/fake', handler);
}
app.get('/real', handler);`)
	result, err := NewTypeScriptExtractor().Extract("shadowed-local.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasRouteEvent(result, basetypes.FrameworkFastify, "/fake") {
		t.Fatal("unrelated local receiver produced a Fastify route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkFastify, "/real") {
		t.Fatal("outer Fastify receiver route missing")
	}
}

// TestTSFastifyRequirePluginShadowing rejects locally rebound CommonJS loaders.
func TestTSFastifyRequirePluginShadowing(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
function parameter(require: (path: string) => any) {
  app.register(require('./fake-parameter'), {prefix: '/fake-parameter'});
}
function local() {
  const require = (path: string) => ({path});
  app.register(require('./fake-local'), {prefix: '/fake-local'});
}
app.register(require('./real'), {prefix: '/real'});`)
	result, err := NewTypeScriptExtractor().Extract("fastify-shadowed-require.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/fake-parameter", "/fake-local"} {
		if hasTSFastifyRouterFact(result, basetypes.RouterOperationMount, "fake-parameter", "app", path) ||
			hasTSFastifyRouterFact(result, basetypes.RouterOperationMount, "fake-local", "app", path) {
			t.Fatalf("shadowed require produced Fastify mount %s", path)
		}
	}
	if !hasTSFastifyRouterFact(result, basetypes.RouterOperationMount, "real", "app", "/real") {
		t.Fatal("unshadowed CommonJS plugin mount missing")
	}
}
