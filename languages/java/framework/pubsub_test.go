package framework_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaPubSubAdditionalTransports keeps topic identities transport-specific.
func TestJavaPubSubAdditionalTransports(t *testing.T) {
	const source = `class Messaging {
 void rabbit() { rabbitTemplate.send("orders", payload); }
 void nats() { natsConnection.publish("orders", payload); }
 void pulsar() { pulsarClient.produce("orders", payload); }
 void jms() { jmsTemplate.send("orders", payload); }
 void dynamic(String topic) { rabbitTemplate.send(topic, payload); }
}`
	result, err := java.NewJavaExtractor().Extract("Messaging.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{2: "rabbitmq", 3: "nats", 4: "pulsar", 5: "unknown"}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		if edge.Line == 6 {
			t.Errorf("dynamic topic produced event: %#v", edge)
		}
		if transport, ok := want[edge.Line]; ok {
			if edge.Meta[basetypes.MetaTransport] != transport {
				t.Errorf("line %d transport=%v, want %q", edge.Line, edge.Meta[basetypes.MetaTransport], transport)
			}
			seen[edge.Line] = true
		}
	}
	for line := range want {
		if !seen[line] {
			t.Errorf("missing transport event at line %d", line)
		}
	}
}

func TestJavaPubSubSeparatesPublisherAndSubscriberRoles(t *testing.T) {
	source := []byte(`class Messaging {
    void publish() { kafkaTemplate.send("orders.created", payload); }
    void subscribe() { KafkaConsumer.subscribe("orders.created"); }
}`)
	result, err := java.NewJavaExtractor().Extract("Messaging.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Name == "orders.created" {
			if node.StartLine <= 0 || node.EndLine < node.StartLine {
				t.Fatalf("event node location = %d-%d, want a valid range", node.StartLine, node.EndLine)
			}
		}
	}
	assertJavaPubSubRoleEdge(t, result.Edges, basetypes.EdgeEmits, basetypes.PubSubRolePublish)
	assertJavaPubSubRoleEdge(t, result.Edges, basetypes.EdgeListensOn, basetypes.PubSubRoleSubscribe)
}

func assertJavaPubSubRoleEdge(t *testing.T, edges []*basetypes.Edge, kind basetypes.EdgeKind, role string) {
	t.Helper()
	for _, edge := range edges {
		if edge != nil && edge.Kind == kind && edge.Meta[basetypes.MetaRole] == role {
			return
		}
	}
	t.Fatalf("missing %s edge with role %q", kind, role)
}

// TestJavaPubSubRepeatedCallOwnership keeps identical calls in their own methods.
func TestJavaPubSubRepeatedCallOwnership(t *testing.T) {
	source := []byte(`class Messaging {
 void first() {
  kafkaTemplate.send("orders.created", payload);
 }
 void second() {
  kafkaTemplate.send("orders.created", payload);
 }
}`)
	result, err := java.NewJavaExtractor().Extract("Messaging.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{3: "first", 6: "second"}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits || basetypes.ToNodeFromID(edge.To).Name != "orders.created" {
			continue
		}
		if name, ok := want[edge.Line]; ok && basetypes.ToNodeFromID(edge.From).Name == name {
			delete(want, edge.Line)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing publisher ownership at lines %v", want)
	}
}

// TestJavaPubSubTransportPerCall keeps Kafka and Redis contracts separate in one file.
func TestJavaPubSubTransportPerCall(t *testing.T) {
	source := []byte(`class Messaging {
 void kafka() { kafkaTemplate.send("orders", payload); }
 void redis() { redisTemplate.publish("orders", payload); }
}`)
	result, err := java.NewJavaExtractor().Extract("Messaging.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"kafka": "kafka", "redis": "redis"}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits || basetypes.ToNodeFromID(edge.To).Name != "orders" {
			continue
		}
		owner := basetypes.ToNodeFromID(edge.From).Name
		if transport, ok := want[owner]; ok {
			if edge.Meta[basetypes.MetaTransport] != transport {
				t.Errorf("%s transport=%v, want %s", owner, edge.Meta[basetypes.MetaTransport], transport)
			}
			delete(want, owner)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing publisher facts for %v", want)
	}
}

// TestJavaPubSubIgnoresTextAndKeepsSameLineCalls checks AST call evidence.
func TestJavaPubSubIgnoresTextAndKeepsSameLineCalls(t *testing.T) {
	source := []byte(`class Messaging {
 void run() {
  // kafkaTemplate.send("fake.comment", payload);
  String sample = "redisTemplate.publish(\"fake.string\", payload)";
  kafkaTemplate.send("real.kafka", payload); redisTemplate.publish("real.redis", payload);
 }
}`)
	result, err := java.NewJavaExtractor().Extract("Messaging.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"real.kafka": "kafka", "real.redis": "redis"}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits {
			continue
		}
		topic := basetypes.ToNodeFromID(edge.To).Name
		transport, ok := want[topic]
		if !ok {
			t.Errorf("unexpected publisher topic %q", topic)
			continue
		}
		if edge.Meta[basetypes.MetaTransport] != transport || edge.Line != 5 {
			t.Errorf("%s: transport=%v line=%d", topic, edge.Meta[basetypes.MetaTransport], edge.Line)
		}
		delete(want, topic)
	}
	if len(want) != 0 {
		t.Errorf("missing topics %v", want)
	}
}

// TestJavaPubSubSameLineMethods checks exact AST ownership of route events.
func TestJavaPubSubSameLineMethods(t *testing.T) {
	source := []byte(`class Messaging { void first() { kafkaTemplate.send("one", payload); } void second() { redisTemplate.publish("two", payload); } }`)
	result, err := java.NewJavaExtractor().Extract("Messaging.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"one": "first", "two": "second"}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeEmits {
			continue
		}
		topic := basetypes.ToNodeFromID(edge.To).Name
		if owner, ok := want[topic]; ok {
			if basetypes.ToNodeFromID(edge.From).Name != owner {
				t.Errorf("%s owner=%s, want %s", topic, basetypes.ToNodeFromID(edge.From).Name, owner)
			}
			delete(want, topic)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing pubsub facts %v", want)
	}
}

// TestJavaPubSubSameLineTopicTransportIdentity keeps distinct topic contracts.
func TestJavaPubSubSameLineTopicTransportIdentity(t *testing.T) {
	source := []byte(`class Messaging { void run() { kafkaTemplate.send("orders", payload); redisTemplate.publish("orders", payload); } }`)
	result, err := java.NewJavaExtractor().Extract("Messaging.java", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"kafka": false, "redis": false}
	ids := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Name != "orders" {
			continue
		}
		transport, _ := node.Meta[basetypes.MetaTransport].(string)
		if _, ok := want[transport]; !ok {
			t.Errorf("unexpected transport %q", transport)
			continue
		}
		want[transport] = true
		ids[node.ID] = true
	}
	for transport, found := range want {
		if !found {
			t.Errorf("missing %s topic event", transport)
		}
	}
	if len(ids) != 2 {
		t.Errorf("same-line topic identities=%d, want two", len(ids))
	}
}
