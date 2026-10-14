package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSPartialSourceKeepsFactsConservative checks editor snapshots and incomplete constructs.
func TestTSPartialSourceKeepsFactsConservative(t *testing.T) {
	cases := []struct {
		name, src string
		noRoute   bool
	}{
		{"incomplete generic", "interface Child extends Parent<Map<string, number>,", false},
		{"incomplete method", "class Service { @Inject('TOKEN') private value: ", false},
		{"incomplete call", "function run(arg: string) { return fetch(arg", false},
		{"incomplete arrow", "const handler = (input: Item) => ({value: input", false},
		{"incomplete destructuring", "const {name, details: {id}} = response; function use() { sink(id", false},
		{"incomplete JSX", "const View = () => <Panel><Card title={value}", false},
		{"incomplete decorator", "@Controller('api') class C { @Get( endpoint() {} }", false},
		{"missing object path", "import fastify from 'fastify'; const app=fastify(); app.route({method:'GET', handler});", true},
		{"missing object method", "import fastify from 'fastify'; const app=fastify(); app.route({url:'/x', handler});", true},
		{"dynamic object path", "import fastify from 'fastify'; const app=fastify(); app.route({url:prefix, method:'GET'});", true},
		{"computed route key", "import fastify from 'fastify'; const app=fastify(); app.route({[key]:'/x', method:'GET'});", true},
		{"unproven hapi", "const server={route() {}}; server.route({path:'/x', method:'GET'});", true},
		{"incomplete trpc", "const router=createTRPCRouter({find:publicProcedure.query(});", false},
		{"incomplete provider", "class Mod { static forRoot(){ return {providers:[{provide:'X', useClass:}]}; }}", false},
		{"incomplete websocket", "@WebSocketGateway({port:}) class Gateway { @SubscribeMessage( handle() {} }", false},
		{"mixed fastify methods", "import fastify from 'fastify'; const app=fastify(); app.route({url:'/partial', method:['GET', dynamicMethod], handler});", true},
		{"partial fastify mount", "import fastify from 'fastify'; const app=fastify(); app.register(require('./plugin'), {prefix: });", true},
		{"partial hapi route", "import Hapi from '@hapi/hapi'; const server=Hapi.server(); server.route({method:'GET', path: });", true},
		{"partial typeorm decorator", "import {Entity} from 'typeorm'; @Entity({name: }) class Broken {}", true},
		{"partial trpc procedure", "const appRouter=createTRPCRouter({query: publicProcedure.query(});", true},
		{"partial computed key", "const appRouter=createTRPCRouter({[key]: publicProcedure.query(() => 1)});", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract("partial.tsx", []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node != nil && node.StartLine < 0 {
					t.Fatalf("negative source line: %+v", node)
				}
				if tc.noRoute && node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					t.Fatalf("incomplete route became a confirmed event: %+v", node)
				}
			}
		})
	}
}
