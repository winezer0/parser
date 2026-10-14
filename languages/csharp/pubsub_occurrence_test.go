package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpPubSubUsesASTOccurrences checks owners and rejects textual decoys.
func TestCSharpPubSubUsesASTOccurrences(t *testing.T) {
	src := []byte(`class Bus { void First() { KafkaProducer.Publish("TOPIC"); KafkaProducer.Publish("TOPIC"); } void Second() { KafkaProducer.Publish("TOPIC"); } void Dynamic(string key) { KafkaProducer.Publish(key); } void Decoy() { FakeKafkaProducer.Publish("FAKE"); } }
// KafkaProducer.Publish("COMMENT")
`)
	result, err := NewCSharpExtractor().Extract("Bus.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	keys := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			owners[node.ID] = node.Name
		}
		if node.Kind == basetypes.KindEvent {
			keys[node.ID] = node.Name
		}
	}
	counts := map[string]int{}
	cols := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits || keys[edge.To] != "TOPIC" {
			continue
		}
		counts[owners[edge.From]]++
		cols[edge.SourceCol] = true
	}
	if counts["First"] != 2 || counts["Second"] != 1 || len(counts) != 2 || len(cols) != 3 {
		t.Fatalf("pubsub counts=%v cols=%v keys=%v", counts, cols, keys)
	}
	for _, key := range keys {
		if key != "TOPIC" {
			t.Fatalf("spurious topic=%q", key)
		}
	}
}

// TestCSharpPubSubTransportUsesCallReceiver checks independent transport IDs.
func TestCSharpPubSubTransportUsesCallReceiver(t *testing.T) {
	src := []byte(`class Bus { void Send() { KafkaProducer.Publish("TOPIC"); Redis.Publish("TOPIC"); RabbitMQ.Publish("TOPIC"); NATS.Publish("TOPIC"); ServiceBus.Publish("TOPIC"); } }`)
	result, err := NewCSharpExtractor().Extract("Transports.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	transports := map[string]bool{}
	ids := map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Name != "TOPIC" {
			continue
		}
		transport, _ := node.Meta[basetypes.MetaTransport].(string)
		transports[transport] = true
		if ids[node.ID] {
			t.Fatalf("transport event identity collided: %s", node.ID)
		}
		ids[node.ID] = true
	}
	for _, transport := range []string{"kafka", "redis", "rabbitmq", "nats", "azure-service-bus"} {
		if !transports[transport] {
			t.Fatalf("missing %s event: %v", transport, transports)
		}
	}
	if len(transports) != 5 {
		t.Fatalf("unexpected transport events=%v", transports)
	}
}
