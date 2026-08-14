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
