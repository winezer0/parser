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

func TestTypeScriptFastifyRegisterPrefixDoesNotAlterParentRoutes(t *testing.T) {
	source := []byte(`import fastify from "fastify";
const app = fastify();
app.register(plugin, { prefix: "/api" });
app.get("/users", getUsers);`)
	result, err := NewTypeScriptExtractor().Extract("routes.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasRouteEvent(result, basetypes.FrameworkFastify, "/users") {
		t.Fatal("missing parent Fastify route")
	}
	if hasRouteEvent(result, basetypes.FrameworkFastify, "/api/users") {
		t.Fatal("plugin prefix incorrectly applied to parent route")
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

// TestTypeScriptFastifyPluginExportForms checks the router identity of common exports.
func TestTypeScriptFastifyPluginExportForms(t *testing.T) {
	tests := []struct {
		name, source, file, symbol, receiver string
	}{
		{"named", "export default async function routes(fastify: FastifyInstance) { fastify.get('/items', list); }", "named.ts", "routes", "fastify"},
		{"unnamed", "export default async function(fastify: FastifyInstance) { fastify.get('/items', list); }", "catalog.ts", "catalog", "fastify"},
		{"commonjs_unnamed", "module.exports = function(fastify: FastifyInstance) { fastify.get('/items', list); }", "legacy.ts", "legacy", "fastify"},
		{"arrow", "module.exports = async (fastify) => { fastify.get('/items', list); };", "arrow.ts", "arrow", "fastify"},
		{"esm_arrow", "export default async (fastify: FastifyInstance) => { fastify.get('/items', list); };", "esm-arrow.ts", "esm-arrow", "fastify"},
		{"esm_arrow_app", "export default (app) => { app.route({url: '/items', method: 'GET', handler: list}); };", "esm-app.ts", "esm-app", "app"},
		{"directory_index", "export default async function(fastify: FastifyInstance) { fastify.get('/items', list); }", "modules/catalog/index.ts", "catalog", "fastify"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract(tc.file, []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !hasTSFastifyRouterFact(result, basetypes.RouterOperationExport, tc.symbol, tc.receiver, "") {
				t.Fatalf("missing %s Fastify export fact", tc.symbol)
			}
			if !hasTSFastifyRoute(result, "/items", tc.receiver) {
				t.Fatalf("missing %s Fastify route", tc.receiver)
			}
		})
	}
}

// TestTypeScriptFastifyRequirePluginMount checks a literal CommonJS plugin path.
func TestTypeScriptFastifyRequirePluginMount(t *testing.T) {
	source := []byte("import fastify from 'fastify';\nconst app = fastify();\napp.register(require('./catalog'), {prefix: '/api'});")
	result, err := NewTypeScriptExtractor().Extract("main.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !hasTSFastifyRouterFact(result, basetypes.RouterOperationMount, "catalog", "app", "/api") {
		t.Fatal("missing literal CommonJS Fastify plugin mount")
	}
}

// TestTSFastifyMountIgnoresCommentsAndDynamicPrefix checks actual register calls.
func TestTSFastifyMountIgnoresCommentsAndDynamicPrefix(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
/* app.register(fake, {prefix: '/commented'}); */
app.register(dynamicPlugin, {prefix: dynamicPrefix});
app.register(realPlugin, {prefix: '/actual'});`)
	result, err := NewTypeScriptExtractor().Extract("fastify-mount.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var mounts int
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaRouterOperation] != basetypes.RouterOperationMount {
			continue
		}
		if node.Meta[basetypes.MetaRouterSymbol] != "realPlugin" || node.Meta[basetypes.MetaRouterRawPath] != "/actual" {
			t.Fatalf("unsupported Fastify mount: %v", node.Meta)
		}
		mounts++
	}
	if mounts != 1 {
		t.Fatalf("Fastify mounts=%d, want one", mounts)
	}
}

// TestTSFastifyDirectRoutesIgnoreCommentsAndDynamicPaths checks call evidence.
func TestTSFastifyDirectRoutesIgnoreCommentsAndDynamicPaths(t *testing.T) {
	src := []byte(`import fastify from 'fastify';
const app = fastify();
// app.get('/fake', handler);
const note = "app.post('/string', handler)";
app.get('/real', handler);
app.post(dynamicPath, handler);`)
	result, err := NewTypeScriptExtractor().Extract("fastify-direct.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var routes int
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		if node.Meta[basetypes.MetaPath] != "/real" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
			t.Fatalf("unsupported direct Fastify route: %v", node.Meta)
		}
		routes++
	}
	if routes != 1 {
		t.Fatalf("direct Fastify routes=%d, want one", routes)
	}
}

// TestTSFastifyFactoryImportForms checks documented factory bindings.
func TestTSFastifyFactoryImportForms(t *testing.T) {
	cases := []struct{ name, source string }{
		{"named", "import { fastify as create } from 'fastify'; const app = create(); app.get('/named', handler);"},
		{"namespace", "import * as Fastify from 'fastify'; const app = Fastify.fastify(); app.get('/namespace', handler);"},
		{"commonjs", "const create = require('fastify'); const app = create(); app.get('/commonjs', handler);"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract(tc.name+".ts", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !hasRouteEvent(result, basetypes.FrameworkFastify, "/"+tc.name) {
				t.Fatalf("missing route from %s Fastify factory", tc.name)
			}
		})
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

// TestTSExpressCommonJSExportIdentifiesRouterSymbol checks executable exports.
func TestTSExpressCommonJSExportIdentifiesRouterSymbol(t *testing.T) {
	for _, source := range []string{
		"module.exports = router;",
		"exports.default = router;",
	} {
		t.Run(source, func(t *testing.T) {
			src := []byte("import express from 'express'; const router = express.Router(); router.get('/items', handler); " + source)
			result, err := NewTypeScriptExtractor().Extract("catalog.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !hasTSRouterFact(result, basetypes.FrameworkExpress, basetypes.RouterOperationExport, "catalog", "router", "") {
				t.Fatalf("missing CommonJS router export for %q", source)
			}
		})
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
	if !hasRouteEvent(result, basetypes.FrameworkTRPC, "appRouter.user") {
		t.Fatal("missing tRPC provider route")
	}
	if !hasRouteEvent(result, basetypes.FrameworkTRPC, "app.user") {
		t.Fatal("missing tRPC consumer route")
	}
}

// TestTSTrpcProviderAndConsumerShareProcedureContract checks route key identity.
func TestTSTrpcProviderAndConsumerShareProcedureContract(t *testing.T) {
	source := []byte(`const appRouter = createTRPCRouter({
  user: publicProcedure.query(async () => ({ok: true})),
});
const result = trpc.appRouter.user.useQuery();
const other = {random: foo.query(() => 1)};
function unrelated() { return query({}); }`)
	result, err := NewTypeScriptExtractor().Extract("trpc-contract.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var matched int
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaFramework] != basetypes.FrameworkTRPC {
			continue
		}
		if node.Meta[basetypes.MetaPath] == "appRouter.user" {
			matched++
		}
		if node.Meta[basetypes.MetaPath] == "appRouter.query" || node.Meta[basetypes.MetaPath] == "appRouter.random" {
			t.Fatalf("incorrect tRPC procedure path: %v", node.Meta[basetypes.MetaPath])
		}
	}
	if matched == 0 {
		t.Fatal("missing matching tRPC procedure contract")
	}
}

// TestTSTrpcRoutersKeepDistinctNames checks same-file provider identities.
func TestTSTrpcRoutersKeepDistinctNames(t *testing.T) {
	src := []byte(`const users = createTRPCRouter({list: publicProcedure.query(() => [])});
const admin = createTRPCRouter({remove: publicProcedure.mutation(() => true)});`)
	result, err := NewTypeScriptExtractor().Extract("routers.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"users.list", "admin.remove"} {
		if !hasRouteEvent(result, basetypes.FrameworkTRPC, path) {
			t.Errorf("missing tRPC route %s", path)
		}
	}
	if hasRouteEvent(result, basetypes.FrameworkTRPC, "users.remove") {
		t.Fatal("second router borrowed the first router name")
	}
}

// TestTSFastifyObjectRouteIgnoresCommentsAndDynamicValues keeps route evidence tied to AST values.
func TestTSFastifyObjectRouteIgnoresCommentsAndDynamicValues(t *testing.T) {
	src := []byte(`import fastify from "fastify";
const app = fastify();
app.route({
  // url: "/fake", method: "DELETE"
  url: "/real", method: ["GET", "POST"], handler,
});
app.route({ url: dynamicPath, method: "GET", handler });
app.route({ url: "/dynamic-method", method: dynamicMethod, handler });
app.route(dynamicRoute, { url: "/second-argument", method: "DELETE", handler });`)
	result, err := NewTypeScriptExtractor().Extract("fastify-object.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkFastify || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
		if path != "/real" || (method != "GET" && method != "POST") {
			t.Fatalf("unsupported Fastify route fact: path=%q method=%q", path, method)
		}
		methods[method] = true
	}
	if !methods["GET"] || !methods["POST"] || len(methods) != 2 {
		t.Fatalf("missing static Fastify method facts: %v", methods)
	}
}

// TestTSHapiObjectRouteIgnoresCommentsAndDynamicValues verifies AST route fields.
func TestTSHapiObjectRouteIgnoresCommentsAndDynamicValues(t *testing.T) {
	src := []byte(`import Hapi, { otherFactory } from "@hapi/hapi";
const server = Hapi.server();
server.route({
  // path: "/fake", method: "DELETE"
  path: "/real", method: ["GET", "POST"], handler,
});
server.route({ path: dynamicPath, method: "GET", handler });
server.route({ path: "/dynamic-method", method: dynamicMethod, handler });
server.route(dynamicRoute, { path: "/second-argument", method: "DELETE", handler });
const shadow = otherFactory.server();
shadow.route({ path: "/named-import", method: "DELETE", handler });
const unrelated = { route(value: unknown) {} };
unrelated.route({ path: "/unrelated", method: "DELETE", handler });`)
	result, err := NewTypeScriptExtractor().Extract("hapi-object.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkHapi || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		method, _ := node.Meta[basetypes.MetaHTTPMethod].(string)
		if path != "/real" || (method != "GET" && method != "POST") {
			t.Fatalf("unsupported Hapi route fact: path=%q method=%q", path, method)
		}
		methods[method] = true
	}
	if !methods["GET"] || !methods["POST"] || len(methods) != 2 {
		t.Fatalf("missing static Hapi method facts: %v", methods)
	}
}

// TestTSObjectRoutesAcceptOnlyStaticTemplateLiterals checks interpolation evidence.
func TestTSObjectRoutesAcceptOnlyStaticTemplateLiterals(t *testing.T) {
	tests := []struct {
		name, source, framework string
	}{
		{"fastify", "import fastify from 'fastify'; const app = fastify(); app.route({url: `/fixed`, method: `GET`, handler}); app.route({url: `/users/${id}`, method: 'POST', handler});", basetypes.FrameworkFastify},
		{"hapi", "import Hapi from '@hapi/hapi'; const server = Hapi.server(); server.route({path: `/fixed`, method: `GET`, handler}); server.route({path: `/users/${id}`, method: 'POST', handler});", basetypes.FrameworkHapi},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract(tc.name+"-templates.ts", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var fixed int
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != tc.framework || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
					continue
				}
				if node.Meta[basetypes.MetaPath] != "/fixed" || node.Meta[basetypes.MetaHTTPMethod] != "GET" {
					t.Fatalf("dynamic template became a route: %v", node.Meta)
				}
				fixed++
			}
			if fixed != 1 {
				t.Fatalf("static template routes=%d, want one", fixed)
			}
		})
	}
}

// TestTSFastifyReceiverEvidenceIgnoresCommentedFactories checks import and export proof.
func TestTSFastifyReceiverEvidenceIgnoresCommentedFactories(t *testing.T) {
	src := []byte(`/* import fastify from 'fastify'; const app = fastify();
export default function(plugin) {} */
const app = {route(value: unknown) {}};
const plugin = {route(value: unknown) {}};
app.route({url: '/fake-factory', method: 'GET', handler});
plugin.route({url: '/fake-plugin', method: 'POST', handler});`)
	result, err := NewTypeScriptExtractor().Extract("commented-fastify.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
			t.Fatalf("commented Fastify evidence produced route: %v", node.Meta)
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastify && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRouterFact {
			t.Fatalf("commented Fastify export produced router fact: %v", node.Meta)
		}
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
