package routing_test

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/graphrelations"
	"github.com/winezer0/parser/languages/javascript"
)

// TestFastifyObjectRegistrationPreservesMethodsAndPrefix checks multi-method registration.
func TestFastifyObjectRegistrationPreservesMethodsAndPrefix(t *testing.T) {
	source := []byte(`import fastify from 'fastify';
const app = fastify();
app.register(plugin, { prefix: '/v1' });
app.route({ method: ['GET', 'POST'], url: '/users/:id', handler: showUser });
app.get('/health', health);`)
	result, err := javascript.NewJavaScriptExtractor().Extract("api.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"GET /v1/users/{p1}": 4, "POST /v1/users/{p1}": 4, "GET /v1/health": 5}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		method := node.Meta[basetypes.MetaHTTPMethod].(string)
		path := node.Meta[basetypes.MetaPath].(string)
		key := fmt.Sprintf("%s %s", method, path)
		if node.StartLine != want[key] || node.Meta[basetypes.MetaContractID] != graphrelations.BuildContractID("http", method, path) {
			t.Errorf("Fastify route %s has wrong position or contract: %#v", key, node)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing Fastify routes: %#v", want)
	}
}

// TestRouterExportAndMountFacts preserves cross-file routing evidence.
func TestRouterExportAndMountFacts(t *testing.T) {
	tests := []struct {
		name, path, source, framework, operation, symbol, parent, rawPath string
	}{
		{"express export", "routes.js", "const express = require('express'); const router = express.Router();\nrouter.get('/users', show); module.exports = router;", basetypes.FrameworkExpress, basetypes.RouterOperationExport, "routes", "router", ""},
		{"express mount", "main.js", "const express = require('express'); const app = express();\napp.use('/api', routes);", basetypes.FrameworkExpress, basetypes.RouterOperationMount, "routes", "app", "/api"},
		{"fastify export", "routes.js", "module.exports = async function routes(fastify) { fastify.get('/users', show); };", basetypes.FrameworkFastify, basetypes.RouterOperationExport, "routes", "fastify", ""},
		{"fastify mount", "main.js", "import fastify from 'fastify'; const app = fastify();\napp.register(routes, { prefix: '/api' });", basetypes.FrameworkFastify, basetypes.RouterOperationMount, "routes", "app", "/api"},
		{"fastify arrow export", "orders.js", "module.exports = (fastify) => { fastify.get('/orders', show); };", basetypes.FrameworkFastify, basetypes.RouterOperationExport, "orders", "fastify", ""},
		{"fastify es export", "orders.js", "export default function routes(fastify) { fastify.get('/orders', show); }", basetypes.FrameworkFastify, basetypes.RouterOperationExport, "routes", "fastify", ""},
		{"fastify require mount", "main.js", "const app = require('fastify')();\napp.register(require('./users'), { prefix: '/api' });", basetypes.FrameworkFastify, basetypes.RouterOperationMount, "users", "app", "/api"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := javascript.NewJavaScriptExtractor().Extract(tc.path, []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != tc.framework || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact {
					continue
				}
				if node.Meta[basetypes.MetaRouterOperation] == tc.operation && node.Meta[basetypes.MetaRouterSymbol] == tc.symbol && node.Meta[basetypes.MetaRouterParent] == tc.parent && node.Meta[basetypes.MetaPath] == tc.rawPath {
					if node.StartLine <= 0 {
						t.Fatalf("router fact has no source line: %#v", node)
					}
					return
				}
			}
			t.Fatalf("missing %s %s fact", tc.framework, tc.operation)
		})
	}
}

// TestFastifyAmbiguousPrefixesKeepLocalRoute checks that conflicting mounts are not guessed.
func TestFastifyAmbiguousPrefixesKeepLocalRoute(t *testing.T) {
	source := []byte(`const app = require('fastify')();
app.register(alpha, { prefix: '/a' });
app.register(beta, { prefix: '/b' });
app.route({ method: 'ALL', url: '/items', handler: show });`)
	result, err := javascript.NewJavaScriptExtractor().Extract("api.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			if node.Meta[basetypes.MetaHTTPMethod] != "ANY" || node.Meta[basetypes.MetaPath] != "/items" {
				t.Fatalf("ambiguous Fastify route = %#v", node.Meta)
			}
			return
		}
	}
	t.Fatal("missing Fastify ALL route")
}
