package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSNestWebSocketQuotedNamespaceKey preserves static values and rejects dynamic ones.
func TestTSNestWebSocketQuotedNamespaceKey(t *testing.T) {
	src := []byte(`import { SubscribeMessage, WebSocketGateway } from '@nestjs/websockets';
const prefix = '/dynamic';
@WebSocketGateway({ 'namespace': prefix })
export class DynamicGateway {
  @SubscribeMessage('known')
  handleKnown() {}
}

@WebSocketGateway({ 'namespace': '/chat' })
export class ChatGateway {
  @SubscribeMessage('saved')
  handleSaved() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("ws-quoted.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
			paths[node.Name] = true
		}
	}
	if !paths["/chat/saved"] || paths["/known"] {
		t.Fatalf("quoted namespace paths=%v", paths)
	}
}

// TestTSNestGatewaySpreadKeepsNamespaceEvidence checks object write order.
func TestTSNestGatewaySpreadKeepsNamespaceEvidence(t *testing.T) {
	src := []byte(`import { WebSocketGateway, SubscribeMessage } from '@nestjs/websockets';
declare const options: {namespace: string};
declare const key: string;
@WebSocketGateway({namespace: '/wrong', ...options})
export class UnknownGateway {
  @SubscribeMessage('event') onEvent() {}
}
@WebSocketGateway({namespace: '/computed', [key]: '/override'})
export class ComputedGateway {
  @SubscribeMessage('event') onEvent() {}
}
@WebSocketGateway({...options, namespace: '/known'})
export class KnownGateway {
  @SubscribeMessage('event') onEvent() {}
}
@WebSocketGateway({port: 9000})
export class DefaultGateway {
  @SubscribeMessage('default') onDefault() {}
}`)
	result, err := NewTypeScriptExtractor().Extract("gateway-spread.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkNestJS && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindWebSocket {
			paths[node.Name]++
		}
	}
	if len(paths) != 2 || paths["/known/event"] != 1 || paths["/default"] != 1 {
		t.Fatalf("gateway websocket paths=%v, want /known/event and /default", paths)
	}
}
