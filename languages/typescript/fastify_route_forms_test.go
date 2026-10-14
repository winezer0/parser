package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSFastifyRouteFormsKeepCanonicalContracts checks object and shorthand routes.
func TestTSFastifyRouteFormsKeepCanonicalContracts(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
function handler() {}
app.route({method: 'ALL', url: '/users/:id', handler});
app.route({method: 'ALL', url: '/users/:id', handler});
app.all('/health/:id', handler);
app.route({method: 'POST', url: '/objects', handler});`)
	result, err := NewTypeScriptExtractor().Extract("fastify-forms.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"ANY /users/{p1}": 2, "ANY /health/{p1}": 1, "POST /objects": 1}
	counts := map[string]int{}
	ids := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
		path, _ := node.Meta[basetypes.MetaPath].(string)
		key := method + " " + path
		if _, ok := want[key]; !ok {
			t.Fatalf("unexpected Fastify route %q: %#v", key, node)
		}
		if ids[node.ID] {
			t.Fatalf("duplicate Fastify occurrence ID %q", node.ID)
		}
		ids[node.ID] = true
		counts[key]++
	}
	for key, count := range want {
		if counts[key] != count {
			t.Errorf("Fastify route %q occurrences=%d, want %d", key, counts[key], count)
		}
	}
}

// TestTSFastifyIncompleteCallsDoNotEmitRoutes checks missing call evidence.
func TestTSFastifyIncompleteCallsDoNotEmitRoutes(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
app.route();
app.get();
app.register(plugin);
app.register(42, {prefix: '/fake'});
app.route({url: '/invalid-method', method: 'G-ET', handler});
app.get('/confirmed', handler);`)
	result, err := NewTypeScriptExtractor().Extract("fastify-incomplete.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaRouterOperation] == basetypes.RouterOperationMount && node.Meta[basetypes.MetaPath] == "/fake" {
			t.Fatalf("numeric plugin produced a Fastify mount: %#v", node.Meta)
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if path, ok := node.Meta[basetypes.MetaPath].(string); ok {
				paths[path]++
			}
		}
	}
	if len(paths) != 1 || paths["/confirmed"] != 1 {
		t.Fatalf("Fastify routes from incomplete calls=%v", paths)
	}
}

// TestTSFastifyObjectOverridesKeepOnlyConfirmedRoutes checks route object write order.
func TestTSFastifyObjectOverridesKeepOnlyConfirmedRoutes(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
declare const options: {url: string; method: 'GET'};
function handler() {}
app.route({method: 'GET', url: '/wrong', ...options, handler});
app.route({...options, method: 'POST', url: '/correct', handler});`)
	result, err := NewTypeScriptExtractor().Extract("fastify-spread.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		count++
		if node.Meta[basetypes.MetaHTTPMethod] != "POST" || node.Meta[basetypes.MetaPath] != "/correct" {
			t.Fatalf("unconfirmed Fastify object route: %#v", node.Meta)
		}
	}
	if count != 1 {
		t.Fatalf("confirmed route count = %d, want 1", count)
	}
}
