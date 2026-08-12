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
