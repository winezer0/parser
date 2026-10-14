package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSObjectRouteOccurrencesPreserveHandlers checks distinct declarations of one contract.
func TestTSObjectRouteOccurrencesPreserveHandlers(t *testing.T) {
	tests := []struct {
		name, source, framework string
	}{
		{"fastify", `import fastify from 'fastify';
const app = fastify();
app.route({method: ['GET', 'POST'], url: '/shared', handler: firstHandler});
app.route({method: 'GET', url: '/shared', handler: secondHandler});
app.get('/shared', thirdHandler); app.get('/shared', fourthHandler);`, basetypes.FrameworkFastify},
		{"hapi", `import Hapi from '@hapi/hapi';
const server = Hapi.server();
server.route({method: ['GET', 'POST'], path: '/shared', handler: firstHandler});
server.route({method: 'GET', path: '/shared', handler: secondHandler}); server.route({method: 'GET', path: '/shared', handler: thirdHandler});`, basetypes.FrameworkHapi},
	}
	for _, test := range tests {
		for _, mode := range []struct {
			name string
			opts pipeline.ExtractOptions
		}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
			t.Run(test.name+"/"+mode.name, func(t *testing.T) {
				result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("route-occurrences.ts", []byte(test.source), nil)
				if err != nil {
					t.Fatal(err)
				}
				handlers := map[string]bool{}
				post := false
				for _, node := range result.Nodes {
					if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != test.framework || node.Meta[basetypes.MetaPath] != "/shared" {
						continue
					}
					method := node.Meta[basetypes.MetaHTTPMethod]
					if method == "POST" {
						post = true
					}
					if method != "GET" {
						continue
					}
					if names, ok := node.Meta[basetypes.MetaRouteHandlers].([]string); ok && len(names) == 1 {
						handlers[names[0]] = true
					}
				}
				if !post || !handlers["firstHandler"] || !handlers["secondHandler"] || !handlers["thirdHandler"] || (test.name == "fastify" && !handlers["fourthHandler"]) || len(handlers) != map[string]int{"fastify": 4, "hapi": 3}[test.name] {
					t.Fatalf("POST=%v GET handlers=%v", post, handlers)
				}
			})
		}
	}
}
