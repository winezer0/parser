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
		if node.Meta[basetypes.MetaFramework] == framework && node.Meta[basetypes.MetaPath] == path {
			return true
		}
	}
	return false
}
