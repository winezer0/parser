package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJSExpressRouteDetection(t *testing.T) {
	src := []byte(`const express = require('express');
const app = express();
app.get('/users', (req, res) => { res.json([]); });
app.post('/users', (req, res) => { res.json({}); });
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("app.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "express" {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 Express route nodes, got %d", count)
	}
}

func TestJSExpressRouteRegistrationDoesNotEmitCall(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("app.js", []byte(`const express = require('express');
const app = express();
app.get('/users', listUsers);`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Method == "get" {
			t.Fatalf("Express route registration emitted EdgeCalls: %#v", edge)
		}
	}
}

// TestJSRouteRegistrationFiltersOnlyItsCallSite protects same-line business calls.
func TestJSRouteRegistrationFiltersOnlyItsCallSite(t *testing.T) {
	cases := []struct {
		name, source string
	}{
		{name: "express", source: "const express = require('express'); const app = express();\napp.get('/users', handler); sink(1);"},
		{name: "fastify", source: "import fastify from 'fastify'; const app = fastify();\napp.get('/users', handler); sink(1);"},
		{name: "hono", source: "import { Hono } from 'hono'; const app = new Hono();\napp.get('/users', handler); sink(1);"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaScriptExtractor().Extract(tc.name+".js", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var fileID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFile {
					fileID = node.ID
				}
			}
			seenSink := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Line != 2 {
					continue
				}
				endpoint := basetypes.ToNodeFromID(edge.To)
				if endpoint.Method == "get" {
					t.Errorf("route registration retained a call: %#v", edge)
				}
				if endpoint.Name == "sink" {
					seenSink++
					if edge.From != fileID || edge.SourceCol == 0 {
						t.Errorf("business call owner/site = %#v, want file %q", edge, fileID)
					}
				}
			}
			if seenSink != 1 {
				t.Errorf("same-line business calls = %d, want 1", seenSink)
			}
		})
	}
}

func TestJSNamedRouteHandlerMetadata(t *testing.T) {
	src := []byte(`const express = require('express');
const app = express();
function listUsers(req, res) { res.json([]); }
app.get('/users', listUsers);
`)
	result, err := NewJavaScriptExtractor().Extract("app.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkExpress {
			continue
		}
		handlers, ok := node.Meta[basetypes.MetaRouteHandlers].([]string)
		if !ok || len(handlers) != 1 || handlers[0] != "listUsers" {
			t.Fatalf("unexpected route handlers: %#v", node.Meta[basetypes.MetaRouteHandlers])
		}
		return
	}
	t.Fatal("expected Express route event")
}

// TestJSFastifyRoutesAreNotExpress verifies Fastify identity and method arrays.
func TestJSFastifyRoutesAreNotExpress(t *testing.T) {
	src := []byte(`const fastify = require('fastify')();
function listUsers(req, reply) {}
fastify.get('/users', listUsers);
fastify.route({ method: ['POST', 'PUT'], url: '/users', handler: listUsers });`)
	result, err := NewJavaScriptExtractor().Extract("app.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent {
			continue
		}
		if node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress {
			t.Fatalf("Fastify route mislabeled Express: %#v", node.Meta)
		}
		if node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify {
			methods[node.Meta[basetypes.MetaHTTPMethod].(string)] = true
		}
	}
	if !methods["GET"] || !methods["POST"] || !methods["PUT"] {
		t.Fatalf("Fastify methods = %#v", methods)
	}
}

// TestJSFastifyDoesNotClaimExpressReceiver verifies mixed framework isolation.
func TestJSFastifyDoesNotClaimExpressReceiver(t *testing.T) {
	src := []byte(`const express = require('express');
const app = express();
const server = require('fastify')();
app.get('/express', expressHandler);
server.get('/fastify', fastifyHandler);`)
	result, err := NewJavaScriptExtractor().Extract("app.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaPath] == "/express" && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify {
			t.Fatalf("Express receiver mislabeled Fastify: %#v", node.Meta)
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaPath] == "/fastify" && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress {
			t.Fatalf("Fastify receiver mislabeled Express: %#v", node.Meta)
		}
	}
}

func TestJSFastifyRegisterPrefix(t *testing.T) {
	source := []byte(`import fastify from "fastify";
const app = fastify();
app.register(plugin, { prefix: "/api" });
app.get("/users", getUsers);`)
	result, err := NewJavaScriptExtractor().Extract("routes.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaPath] == "/api/users" {
			return
		}
	}
	t.Fatal("missing prefixed Fastify route")
}

func TestJSFastifyCrossFileAutoloadFacts(t *testing.T) {
	plugin := []byte(`module.exports = async function routes(fastify) {
  fastify.get('/users', listUsers);
}`)
	result, err := NewJavaScriptExtractor().Extract("routes.js", plugin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasJSFastifyRouterFact(result, basetypes.RouterOperationExport, "routes", "fastify", "") {
		t.Fatal("missing Fastify plugin export fact")
	}
	if !hasJSFastifyRoute(result, "/users", "fastify") {
		t.Fatal("missing Fastify plugin route")
	}

	main := []byte(`import fastify from 'fastify';
const app = fastify();
const routes = require('./routes');
app.register(routes, { prefix: '/api' });`)
	result, err = NewJavaScriptExtractor().Extract("main.js", main, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasJSFastifyRouterFact(result, basetypes.RouterOperationMount, "routes", "app", "/api") {
		t.Fatal("missing Fastify plugin mount fact")
	}
}

func TestJSExpressCrossFileMountFacts(t *testing.T) {
	plugin := []byte(`const express = require('express');
const router = express.Router();
router.get('/users', listUsers);
module.exports = router;`)
	result, err := NewJavaScriptExtractor().Extract("routes.js", plugin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasJSRouterFact(result, basetypes.FrameworkExpress, basetypes.RouterOperationExport, "routes", "router", "") {
		t.Fatal("missing Express router export fact")
	}

	main := []byte(`const express = require('express');
const app = express();
const routes = require('./routes');
app.use('/api', routes);`)
	result, err = NewJavaScriptExtractor().Extract("main.js", main, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasJSRouterFact(result, basetypes.FrameworkExpress, basetypes.RouterOperationMount, "routes", "app", "/api") {
		t.Fatal("missing Express router mount fact")
	}
}

func hasJSFastifyRouterFact(result *basetypes.ExtractionResult, operation, symbol, parent, path string) bool {
	return hasJSRouterFact(result, basetypes.FrameworkFastify, operation, symbol, parent, path)
}

func hasJSRouterFact(result *basetypes.ExtractionResult, framework, operation, symbol, parent, path string) bool {
	for _, node := range result.Nodes {
		if node == nil || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact || node.Meta[basetypes.MetaFramework] != framework {
			continue
		}
		if node.Meta[basetypes.MetaRouterOperation] == operation && node.Meta[basetypes.MetaRouterSymbol] == symbol && node.Meta[basetypes.MetaRouterParent] == parent && node.Meta[basetypes.MetaPath] == path {
			if node.StartLine <= 0 || node.EndLine != node.StartLine {
				return false
			}
			return true
		}
	}
	return false
}

func hasJSFastifyRoute(result *basetypes.ExtractionResult, path, router string) bool {
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaPath] == path && node.Meta[basetypes.MetaRouterSymbol] == router && node.StartLine > 0 && node.EndLine == node.StartLine {
			return true
		}
	}
	return false
}

func TestJSHonoRouteDetection(t *testing.T) {
	src := []byte(`import { Hono } from 'hono'
const app = new Hono()
app.get('/api/items', (c) => c.json([]))
app.post('/api/items', (c) => c.json({}))
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("app.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "hono" {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 Hono route nodes, got %d", count)
	}
}

func TestJSNextJSRouteDetection(t *testing.T) {
	src := []byte(`export async function GET(request) {
    return Response.json({ ok: true });
}
export async function POST(request) {
    return Response.json({ created: true });
}
`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("/project/app/api/users/route.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var count int
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent && n.Meta[basetypes.MetaFramework] == "nextjs" {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("expected at least 2 Next.js route nodes, got %d", count)
	}
}

func TestJSNoFramework(t *testing.T) {
	src := []byte(`function helper() { return 42; }`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("helper.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindEvent {
			t.Fatalf("unexpected event node for non-framework file: %s", n.Name)
		}
	}
}
