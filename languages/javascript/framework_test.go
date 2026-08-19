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
