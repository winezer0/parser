package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTypeScriptIndexedObjectRoutesPreserveMultilineFastifyAndHapiRoutes verifies AST-backed object scanning.
func TestTypeScriptIndexedObjectRoutesPreserveMultilineFastifyAndHapiRoutes(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		framework string
		path      string
	}{
		{
			name: "fastify",
			source: `import fastify from "fastify";
const app = fastify();
app.route({
  method: "GET",
  url: "/users/:id",
  handler: getUser,
});
`,
			framework: basetypes.FrameworkFastify,
			path:      "/users/{p1}",
		},
		{
			name: "hapi",
			source: `import Hapi from "@hapi/hapi";
const server = Hapi.server();
server.route({
  method: "POST",
  path: "/users/{id}",
  handler: updateUser,
});
`,
			framework: basetypes.FrameworkHapi,
			path:      "/users/{p1}",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract(test.name+".ts", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !hasRouteEvent(result, test.framework, test.path) {
				t.Fatalf("missing %s route %s", test.framework, test.path)
			}
			for _, node := range result.Nodes {
				if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != test.framework || node.Meta[basetypes.MetaPath] != test.path {
					continue
				}
				if node.StartLine <= 0 || node.EndLine != node.StartLine {
					t.Fatalf("route %s location = %d-%d, want a valid single-line location", test.path, node.StartLine, node.EndLine)
				}
			}
		})
	}
}

// TestTypeScriptFastifyMethodArray verifies every declared method is emitted.
func TestTypeScriptFastifyMethodArray(t *testing.T) {
	source := []byte(`import fastify from "fastify";
const app = fastify();
function handler() {}
app.route({ method: ["GET", "POST"], url: "/items", handler });`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify {
			method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
			methods[method] = true
		}
	}
	if !methods["GET"] || !methods["POST"] {
		t.Fatalf("Fastify methods = %#v", methods)
	}
}

func TestTypeScriptFastifyRegisterPrefix(t *testing.T) {
	source := []byte(`import fastify from "fastify";
const app = fastify();
app.register(plugin, { prefix: "/api" });
app.get("/users", getUsers);`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasRouteEvent(result, basetypes.FrameworkFastify, "/api/users") {
		t.Fatalf("missing Fastify prefixed route")
	}
}

func TestTypeScriptFastifyCrossFileAutoloadFacts(t *testing.T) {
	plugin := []byte(`export default async function routes(fastify: FastifyInstance) {
  fastify.get('/users', listUsers);
}`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", plugin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasTSFastifyRouterFact(result, basetypes.RouterOperationExport, "routes", "fastify", "") {
		t.Fatal("missing Fastify plugin export fact")
	}
	if !hasTSFastifyRoute(result, "/users", "fastify") {
		t.Fatal("missing Fastify plugin route")
	}

	main := []byte(`import fastify from 'fastify';
import routes from './routes';
const app = fastify();
app.register(routes, { prefix: '/api' });`)
	result, err = NewTypeScriptExtractor().Extract("main.ts", main, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasTSFastifyRouterFact(result, basetypes.RouterOperationMount, "routes", "app", "/api") {
		t.Fatal("missing Fastify plugin mount fact")
	}
}

func TestTypeScriptExpressCrossFileMountFacts(t *testing.T) {
	plugin := []byte(`import express from 'express';
const router = express.Router();
router.get('/users', listUsers);
export default router;`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", plugin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasTSRouterFact(result, basetypes.FrameworkExpress, basetypes.RouterOperationExport, "routes", "router", "") {
		t.Fatal("missing Express router export fact")
	}

	main := []byte(`import express from 'express';
import routes from './routes';
const app = express();
app.use('/api', routes);`)
	result, err = NewTypeScriptExtractor().Extract("main.ts", main, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasTSRouterFact(result, basetypes.FrameworkExpress, basetypes.RouterOperationMount, "routes", "app", "/api") {
		t.Fatal("missing Express router mount fact")
	}
}

func hasTSFastifyRouterFact(result *basetypes.ExtractionResult, operation, symbol, parent, path string) bool {
	return hasTSRouterFact(result, basetypes.FrameworkFastify, operation, symbol, parent, path)
}

func hasTSRouterFact(result *basetypes.ExtractionResult, framework, operation, symbol, parent, path string) bool {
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

func hasTSFastifyRoute(result *basetypes.ExtractionResult, path, router string) bool {
	for _, node := range result.Nodes {
		if node != nil && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaPath] == path && node.Meta[basetypes.MetaRouterSymbol] == router {
			return true
		}
	}
	return false
}

// TestTypeScriptExpressAndFastifyReceiversStayIsolated verifies exact framework evidence.
func TestTypeScriptExpressAndFastifyReceiversStayIsolated(t *testing.T) {
	source := []byte(`import express from "express";
import fastify from "fastify";
const app = express();
const server = fastify();
app.get("/express", expressHandler);
server.get("/fastify", fastifyHandler);`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent {
			continue
		}
		if node.Meta[basetypes.MetaPath] == "/express" && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify {
			t.Fatalf("Express receiver mislabeled Fastify: %#v", node.Meta)
		}
		if node.Meta[basetypes.MetaPath] == "/fastify" && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkExpress {
			t.Fatalf("Fastify receiver mislabeled Express: %#v", node.Meta)
		}
	}
}

// TestTypeScriptIndexedTRPCRoutesPreserveProviderAndConsumer verifies both tRPC contract directions.
func TestTypeScriptIndexedTRPCRoutesPreserveProviderAndConsumer(t *testing.T) {
	source := `const appRouter = createTRPCRouter({
  user: publicProcedure.query(async () => ({ ok: true })),
});
const result = trpc.app.user.useQuery();
`
	result, err := NewTypeScriptExtractor().Extract("trpc.ts", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasRouteEvent(result, basetypes.FrameworkTRPC, "appRouter.query") {
		t.Fatal("missing tRPC provider route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkTRPC, "app.user") {
		t.Fatal("missing tRPC consumer route")
	}
}

// hasRouteEvent checks a framework event without depending on generated node IDs.
func hasRouteEvent(result *basetypes.ExtractionResult, framework, path string) bool {
	if result == nil {
		return false
	}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta == nil {
			continue
		}
		if node.Meta[basetypes.MetaFramework] == framework && node.Meta[basetypes.MetaPath] == path && node.StartLine > 0 && node.EndLine == node.StartLine {
			return true
		}
	}
	return false
}
