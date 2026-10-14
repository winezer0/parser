package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoPubSubSeparatesSameLineOwnersAndTransports checks occurrence identities.
func TestGoPubSubSeparatesSameLineOwnersAndTransports(t *testing.T) {
	src := []byte(`package main
func first(nats interface{ Publish(string) }, kafka interface{ WriteMessages(string) }) { nats.Publish("TOPIC"); kafka.WriteMessages("TOPIC") }; func second(nats interface{ Publish(string) }) { nats.Publish("TOPIC") }`)
	result, err := NewGoExtractor().Extract("Topics.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	events := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction {
			owners[node.ID] = node.Name
		}
		if node.Kind == basetypes.KindEvent {
			transport, _ := node.Meta[basetypes.MetaTransport].(string)
			events[transport+":"+node.Name] = node.ID
		}
	}
	if events["nats:TOPIC"] == "" || events["kafka:TOPIC"] == "" || events["nats:TOPIC"] == events["kafka:TOPIC"] {
		t.Fatalf("events=%v", events)
	}
	counts := map[string]int{}
	cols := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		counts[owners[edge.From]+":"+edge.To]++
		cols[edge.SourceCol] = true
	}
	if counts["first:"+events["nats:TOPIC"]] != 1 || counts["first:"+events["kafka:TOPIC"]] != 1 || counts["second:"+events["nats:TOPIC"]] != 1 || len(cols) != 3 || cols[0] {
		t.Fatalf("counts=%v columns=%v", counts, cols)
	}
}

// TestGoPubSubDoesNotUsePayloadAsTopic rejects a later literal argument.
func TestGoPubSubDoesNotUsePayloadAsTopic(t *testing.T) {
	src := []byte(`package main
func publish(nats interface{ Publish(string, string) }, topic string) { nats.Publish(topic, "PAYLOAD") }`)
	result, err := NewGoExtractor().Extract("Topic.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent {
			t.Fatalf("dynamic topic became event: %+v", node)
		}
	}
}
