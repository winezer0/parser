package routing_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
)

// TestHonoDynamicPathsRemainUnresolved prevents a variable from becoming a concrete route.
func TestHonoDynamicPathsRemainUnresolved(t *testing.T) {
	source := []byte("import { Hono } from 'hono'; const app = new Hono();\n" +
		"const path = '/users';\napp.get(path, handler);\n" +
		"app.get(`/users/${id}`, handler);\napp.get('/fixed', handler);")
	result, err := javascript.NewJavaScriptExtractor().Extract("hono.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkHono {
			paths[node.Meta[basetypes.MetaPath].(string)]++
		}
	}
	if len(paths) != 1 || paths["/fixed"] != 1 {
		t.Fatalf("confirmed Hono routes = %#v, want only /fixed", paths)
	}
}

// TestFrameworkRoutesRequireStaticPaths checks that interpolation is not materialized as a route.
func TestFrameworkRoutesRequireStaticPaths(t *testing.T) {
	tests := []struct {
		name, path, source, framework, expected string
	}{
		{"express", "app.js", "const express = require('express'); const app = express();\n" +
			"app.get(`/users/${id}`, dynamicHandler); app.get(`/fixed`, fixedHandler);", basetypes.FrameworkExpress, "/fixed"},
		{"fastify", "api.js", "const app = require('fastify')();\n" +
			"app.get(`/users/${id}`, dynamicHandler); app.get('/fixed', fixedHandler);", basetypes.FrameworkFastify, "/fixed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := javascript.NewJavaScriptExtractor().Extract(tc.path, []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			paths := map[string]int{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == tc.framework && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					paths[node.Meta[basetypes.MetaPath].(string)]++
				}
			}
			if len(paths) != 1 || paths[tc.expected] != 1 {
				t.Fatalf("confirmed routes = %#v, want only %s", paths, tc.expected)
			}
		})
	}
}

// TestNextJSRouteRequiresExport prevents a local helper from becoming an HTTP endpoint.
func TestNextJSRouteRequiresExport(t *testing.T) {
	source := []byte("function GET() { return Response.json({}); }\nexport function POST() { return Response.json({}); }")
	result, err := javascript.NewJavaScriptExtractor().Extract("/project/app/api/users/[id]/route.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNextJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if node.Meta[basetypes.MetaPath] != "/api/users/{p1}" {
				t.Fatalf("Next.js path = %#v", node.Meta[basetypes.MetaPath])
			}
			methods[node.Meta[basetypes.MetaHTTPMethod].(string)]++
		}
	}
	if len(methods) != 1 || methods["POST"] != 1 {
		t.Fatalf("Next.js methods = %#v, want only exported POST", methods)
	}
}

// TestNextJSExportedArrowRoute checks an exported handler assigned to a constant.
func TestNextJSExportedArrowRoute(t *testing.T) {
	source := []byte("const GET = () => Response.json({});\nexport const POST = () => Response.json({});")
	result, err := javascript.NewJavaScriptExtractor().Extract("/project/app/api/orders/route.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNextJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			methods[node.Meta[basetypes.MetaHTTPMethod].(string)]++
		}
	}
	if len(methods) != 1 || methods["POST"] != 1 {
		t.Fatalf("Next.js arrow routes = %#v, want only exported POST", methods)
	}
}

// TestHonoReceiverNeedsIdentity prevents similarly prefixed variables from claiming routes.
func TestHonoReceiverNeedsIdentity(t *testing.T) {
	source := []byte("import { Hono } from 'hono'; const app = new Hono(); const appFake = {};\nappFake.get('/fake', handler); app.get('/real', handler);")
	result, err := javascript.NewJavaScriptExtractor().Extract("hono.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkHono && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			paths[node.Meta[basetypes.MetaPath].(string)]++
		}
	}
	if len(paths) != 1 || paths["/real"] != 1 {
		t.Fatalf("Hono routes = %#v, want only /real", paths)
	}
}
