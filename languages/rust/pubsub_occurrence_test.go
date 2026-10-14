package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustPubSubUsesASTOccurrences checks repeated calls and transport evidence.
func TestRustPubSubUsesASTOccurrences(t *testing.T) {
	src := []byte(`fn send() { kafka.publish("A"); redis.publish("B"); kafka.publish("A"); }
// nats.publish("COMMENT");
fn other() { let name = "DYNAMIC"; kafka.publish(name); }`)
	result, err := NewRustExtractor().Extract("Topics.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	transportByTopic := map[string]string{}
	ids := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent {
			continue
		}
		transport, _ := node.Meta[basetypes.MetaTransport].(string)
		transportByTopic[node.Name] = transport
		ids[node.Name] = node.ID
	}
	if transportByTopic["A"] != "kafka" || transportByTopic["B"] != "redis" || len(transportByTopic) != 2 {
		t.Fatalf("topics=%v", transportByTopic)
	}
	cols := map[int]bool{}
	count := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		for topic, id := range ids {
			if edge.To == id {
				count[topic]++
				if topic == "A" {
					cols[edge.SourceCol] = true
				}
			}
		}
	}
	if count["A"] != 2 || count["B"] != 1 || len(cols) != 2 || cols[0] {
		t.Fatalf("counts=%v columns=%v", count, cols)
	}
}

// TestRustPubSubTransportMatrix checks per-call transport and subscribe roles.
func TestRustPubSubTransportMatrix(t *testing.T) {
	src := []byte(`fn consume() {
    nats.subscribe("NEWS");
    lapin.publish("NEWS");
    pulsar.publish("NEWS");
    rdkafka.publish("NEWS");
    unrelated.publish("NEWS");
}`)
	result, err := NewRustExtractor().Extract("Matrix.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	events := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent {
			continue
		}
		transport, _ := node.Meta[basetypes.MetaTransport].(string)
		events[transport] = node.ID
	}
	if len(events) != 4 || events["nats"] == "" || events["rabbitmq"] == "" || events["pulsar"] == "" || events["kafka"] == "" {
		t.Fatalf("transport events=%v", events)
	}
	counts := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits && edge.Kind != basetypes.EdgeListensOn {
			continue
		}
		transport, _ := edge.Meta[basetypes.MetaTransport].(string)
		counts[transport]++
		if transport == "nats" && edge.Kind != basetypes.EdgeListensOn {
			t.Errorf("subscribe edge=%+v", edge)
		}
	}
	for transport := range events {
		if counts[transport] != 1 {
			t.Errorf("%s count=%d", transport, counts[transport])
		}
	}
}

// TestRustPubSubClosureOwner keeps a publish edge within its closure.
func TestRustPubSubClosureOwner(t *testing.T) {
	src := []byte(`fn run() { let send = || kafka.publish("IN_CLOSURE"); send(); }`)
	result, err := NewRustExtractor().Extract("Closure.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	closureID := ""
	topicID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Name == "IN_CLOSURE" {
			topicID = node.ID
		}
	}
	if closureID == "" || topicID == "" {
		t.Fatalf("closure=%q topic=%q", closureID, topicID)
	}
	seen := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits || edge.To != topicID {
			continue
		}
		seen = true
		if edge.From != closureID {
			t.Errorf("publish owner=%q, want closure %q", edge.From, closureID)
		}
	}
	if !seen {
		t.Fatal("missing closure publish")
	}
}
