package typescript

import (
	"fmt"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTypeScriptPubSubSeparatesPublisherAndSubscriberRoles(t *testing.T) {
	source := []byte(`function publish() { kafka.publish("orders.created", payload); }
function subscribe() { kafka.subscribe("orders.created", handler); }`)
	result, err := NewTypeScriptExtractor().Extract("events.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertTSPubSubRoleEdge(t, result.Edges, basetypes.EdgeEmits, basetypes.PubSubRolePublish)
	assertTSPubSubRoleEdge(t, result.Edges, basetypes.EdgeListensOn, basetypes.PubSubRoleSubscribe)
}

// TestTypeScriptPubSubUsesCallLocationAndReceiver checks repeated calls and transport evidence.
func TestTypeScriptPubSubUsesCallLocationAndReceiver(t *testing.T) {
	source := []byte(`function first() { kafka.publish("orders", payload); } function second() { kafka.publish("orders", payload); } function other() { redis.publish("orders", payload); }
function ignore() { const text = 'kafka.publish("fake", payload)'; }`)
	result, err := NewTypeScriptExtractor().Extract("topics.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.Name] = node.ID
		}
	}
	want := map[string]string{owners["first"] + ":orders": "kafka", owners["second"] + ":orders": "kafka", owners["other"] + ":orders": "redis"}
	targets := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		topic := result.NodeByID(edge.To)
		if topic == nil {
			t.Fatalf("unknown topic %q", edge.To)
		}
		key := edge.From + ":" + topic.Name
		if transport, ok := want[key]; ok {
			if edge.Meta[basetypes.MetaTransport] != transport {
				t.Fatalf("%s transport=%v, want %s", key, edge.Meta[basetypes.MetaTransport], transport)
			}
			if topic.Meta[basetypes.MetaTransport] != transport {
				t.Fatalf("%s topic transport=%v, want %s", key, topic.Meta[basetypes.MetaTransport], transport)
			}
			if previous := targets[transport]; previous != "" && previous != edge.To {
				t.Fatalf("%s topic was published under two identities: %q and %q", transport, previous, edge.To)
			}
			delete(want, key)
			targets[transport] = edge.To
		}
		if topic.Name == "fake" {
			t.Fatal("string contents emitted a pubsub event")
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing pubsub edges: %v", want)
	}
	if targets["kafka"] == "" || targets["redis"] == "" || targets["kafka"] == targets["redis"] {
		t.Fatalf("transport topic identities merged: %v", targets)
	}
}

// TestTypeScriptPubSubClosureAndDynamicTopic checks owner and topic certainty.
func TestTypeScriptPubSubClosureAndDynamicTopic(t *testing.T) {
	source := []byte(`function outer(topic: string) {
  const publish = () => kafka.publish("ready", topic);
  kafka.publish(topic, "unknown");
  return publish;
}`)
	result, err := NewTypeScriptExtractor().Extract("closure-topics.ts", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID, outerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 2 {
			closureID = node.ID
		}
		if node.Kind == basetypes.KindFunction && node.Name == "outer" {
			outerID = node.ID
		}
	}
	if closureID == "" || outerID == "" {
		t.Fatalf("callable owners missing: closure=%q outer=%q", closureID, outerID)
	}
	var ready bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		if edge.From == closureID && basetypes.ToNodeFromID(edge.To).Name == "ready" && edge.Line == 2 {
			ready = true
		}
		if edge.From == outerID || edge.Line == 3 {
			t.Fatalf("dynamic topic or outer function emitted a PubSub edge: %#v", edge)
		}
	}
	if !ready {
		t.Fatal("closure did not emit the static topic")
	}
}

func assertTSPubSubRoleEdge(t *testing.T, edges []*basetypes.Edge, kind basetypes.EdgeKind, role string) {
	t.Helper()
	for _, edge := range edges {
		if edge != nil && edge.Kind == kind && edge.Meta[basetypes.MetaRole] == role {
			return
		}
	}
	t.Fatalf("missing %s edge with role %q", kind, role)
}

// TestTypeScriptPubSubTransportContracts checks queue transports and static topics.
func TestTypeScriptPubSubTransportContracts(t *testing.T) {
	src := []byte(`function publish() {
  rabbit.send('jobs.created', payload);
  mqtt.push('devices', payload);
  emitter.emit('ready', payload);
  rabbit.send('jobs\u002ecreated', payload);
}
function subscribe() { nats.consume('jobs.created', handler); }`)
	result, err := NewTypeScriptExtractor().Extract("transport-topics.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"2:jobs.created": "rabbitmq", "3:devices": "mqtt", "4:ready": "unknown", "7:jobs.created": "nats"}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits && edge.Kind != basetypes.EdgeListensOn {
			continue
		}
		topic := basetypes.ToNodeFromID(edge.To).Name
		key := fmt.Sprintf("%d:%s", edge.Line, topic)
		transport, ok := want[key]
		if !ok || edge.Meta[basetypes.MetaTransport] != transport {
			t.Fatalf("unexpected PubSub fact %s: %#v", key, edge)
		}
		if edge.Line == 7 && edge.Kind != basetypes.EdgeListensOn || edge.Line != 7 && edge.Kind != basetypes.EdgeEmits {
			t.Fatalf("wrong PubSub direction at %d: %s", edge.Line, edge.Kind)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing PubSub contracts: %v", want)
	}
}
