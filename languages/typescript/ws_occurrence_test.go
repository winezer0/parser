package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSRepeatedWebSocketAndConfigSitesRetainOwners checks distinct source occurrences.
func TestTSRepeatedWebSocketAndConfigSitesRetainOwners(t *testing.T) {
	src := []byte("function first(){ app.ws('/chat'); process.env.TOKEN; }\nfunction second(){ app.ws('/chat'); process.env.TOKEN; }")
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewTypeScriptExtractorWithOptions(opts).Extract("events.ts", src, nil)
		if err != nil {
			t.Fatal(err)
		}
		owners := map[string]string{}
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindFunction {
				owners[node.Name] = node.ID
			}
		}
		ws := map[int]string{}
		config := map[int]string{}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeEmits {
				ws[edge.Line] = edge.From
			}
			if edge.Kind == basetypes.EdgeReadsConfig {
				config[edge.Line] = edge.From
			}
		}
		if ws[1] != owners["first"] || ws[2] != owners["second"] || config[1] != owners["first"] || config[2] != owners["second"] {
			t.Fatalf("ws=%v config=%v owners=%v", ws, config, owners)
		}
	}
}

// TestTSWebSocketCallPathRequiresStaticEvidence checks route path literals.
func TestTSWebSocketCallPathRequiresStaticEvidence(t *testing.T) {
	src := []byte("function run(id: string, prefix: string) {\n" +
		"  app.ws(`/static`);\n" +
		"  app.websocket('/socket');\n" +
		"  app.upgrade('/upgrade');\n" +
		"  app.ws(`/users/${id}`);\n" +
		"  app.ws(prefix);\n" +
		"}")
	result, err := NewTypeScriptExtractor().Extract("websocket-paths.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
			paths[node.Name]++
		}
	}
	if len(paths) != 3 || paths["/static"] != 1 || paths["/socket"] != 1 || paths["/upgrade"] != 1 {
		t.Fatalf("websocket paths=%v, want only three static paths", paths)
	}
}

// TestTSWebSocketAndConfigIgnoreTextLiterals checks only executable syntax emits facts.
func TestTSWebSocketAndConfigIgnoreTextLiterals(t *testing.T) {
	src := []byte(`function run() {
  const example = "app.ws('/fake') process.env.FAKE";
  // app.ws('/comment') process.env.COMMENT
  app.ws('/real'); process.env.REAL;
}`)
	result, err := NewTypeScriptExtractor().Extract("events.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	keys := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
			paths[node.Name] = true
		}
		if node.Kind == basetypes.KindConfigKey {
			keys[node.Name] = true
		}
	}
	if !paths["/real"] || paths["/fake"] || paths["/comment"] || !keys["REAL"] || keys["FAKE"] || keys["COMMENT"] {
		t.Fatalf("websocket paths=%v config keys=%v", paths, keys)
	}
}

// TestTSConfigKeyRequiresGlobalProcess checks lexical process shadowing.
func TestTSConfigKeyRequiresGlobalProcess(t *testing.T) {
	src := []byte(`function local(process: {env: {LOCAL: string}}) { return process.env.LOCAL; }
function global() { return process.env.GLOBAL; }`)
	result, err := NewTypeScriptExtractor().Extract("config.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindConfigKey {
			keys[node.Name] = true
		}
	}
	if keys["LOCAL"] || !keys["GLOBAL"] {
		t.Fatalf("config keys=%v", keys)
	}
}

// TestTSNestWebSocketDynamicKeysStayUnconfirmed rejects invented route paths.
func TestTSNestWebSocketDynamicKeysStayUnconfirmed(t *testing.T) {
	src := []byte(`import { SubscribeMessage, WebSocketGateway } from '@nestjs/websockets';
const namespace = '/dynamic';
const topic = 'dynamic';
@WebSocketGateway({ namespace })
export class DynamicGateway {
  @SubscribeMessage('known')
  handleKnown() {}
}

@WebSocketGateway({ namespace: '/chat' })
export class ChatGateway {
  @SubscribeMessage(topic)
  handleDynamic() {}
  @SubscribeMessage('saved')
  handleSaved() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("ws-dynamic.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
			paths[node.Name] = true
		}
	}
	if !paths["/chat/saved"] || paths["/known"] || paths["/chat/topic"] || paths["/chat/dynamic"] {
		t.Fatalf("websocket paths=%v", paths)
	}
}

// TestTSLocalWebSocketDecoratorsDoNotClaimNestFacts checks provider identity.
func TestTSLocalWebSocketDecoratorsDoNotClaimNestFacts(t *testing.T) {
	src := []byte(`function WebSocketGateway(_path: string): ClassDecorator { return () => {}; }
function SubscribeMessage(_topic: string): MethodDecorator { return () => {}; }
@WebSocketGateway('/fake')
export class LocalGateway {
  @SubscribeMessage('fake')
  handle() {}
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("local-ws.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
					t.Fatalf("local decorator claimed NestJS WebSocket route: %#v", node)
				}
			}
		})
	}
}

// TestTSAliasedNestWebSocketDecoratorsKeepContract checks named import aliases.
func TestTSAliasedNestWebSocketDecoratorsKeepContract(t *testing.T) {
	src := []byte(`import { WebSocketGateway as Gateway, SubscribeMessage as Message } from '@nestjs/websockets';
@Gateway('/chat')
export class ChatGateway {
  @Message('joined')
  handle() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("ws-alias.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
			if node.Name != "/chat/joined" || node.Meta[basetypes.MetaMessage] != "joined" {
				t.Fatalf("wrong aliased WebSocket contract: %#v", node)
			}
			return
		}
	}
	t.Fatal("missing aliased NestJS WebSocket route")
}

// TestTSNestWebSocketSameContractKeepsDistinctHandlers checks route occurrences.
func TestTSNestWebSocketSameContractKeepsDistinctHandlers(t *testing.T) {
	src := []byte(`import { WebSocketGateway, SubscribeMessage } from '@nestjs/websockets';
@WebSocketGateway('/chat')
export class FirstGateway {
  @SubscribeMessage('joined')
  first() {}
}
@WebSocketGateway('/chat')
export class SecondGateway {
  @SubscribeMessage('joined')
  second() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("ws-occurrences.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	handlers := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkNestJS || node.Name != "/chat/joined" {
			continue
		}
		if names, ok := node.Meta[basetypes.MetaRouteHandlers].([]string); ok && len(names) == 1 {
			handlers[names[0]] = true
		}
	}
	if !handlers["first"] || !handlers["second"] || len(handlers) != 2 {
		t.Fatalf("same-contract gateway handlers=%v", handlers)
	}
}
