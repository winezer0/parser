package routing_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
)

// TestRoutingPackageFrameworkBoundary verifies the root extractor invokes each route adapter.
func TestRoutingPackageFrameworkBoundary(t *testing.T) {
	tests := []struct {
		name, path, source, framework, method, route string
	}{
		{"express", "app.js", "const express = require('express'); const app = express(); app.get('/users', listUsers);", basetypes.FrameworkExpress, "GET", "/users"},
		{"fastify", "api.js", "const fastify = require('fastify')(); fastify.post('/items', saveItem);", basetypes.FrameworkFastify, "POST", "/items"},
		{"hono", "hono.js", "import { Hono } from 'hono'; const app = new Hono(); app.get('/api', handler);", basetypes.FrameworkHono, "GET", "/api"},
		{"nextjs", "/project/app/api/items/route.js", "export function GET(request) { return Response.json([]); }", basetypes.FrameworkNextJS, "GET", "/api/items"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := javascript.NewJavaScriptExtractor().Extract(test.path, []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == test.framework &&
					node.Meta[basetypes.MetaHTTPMethod] == test.method && node.Meta[basetypes.MetaPath] == test.route {
					return
				}
			}
			t.Fatalf("missing %s %s %s route", test.framework, test.method, test.route)
		})
	}
}
