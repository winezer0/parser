package csharp

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSharpPubSubTopicUsesResolvedEventID(t *testing.T) {
	src := []byte(`class Producer {
    void Publish() {
        KafkaProducer.Publish("orders.created");
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("Producer.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	node := findCSharpPubSubNode(result.Nodes, "orders.created")
	if node == nil {
		t.Fatal("expected pubsub KindEvent node")
	}
	if strings.HasPrefix(node.ID, "UNRS::") {
		t.Fatalf("expected resolved event node ID, got %q", node.ID)
	}
	if node.StartLine != 3 || node.EndLine != 3 {
		t.Fatalf("event node location = %d-%d, want 3-3", node.StartLine, node.EndLine)
	}
	if !hasCSharpPubSubEdgeTo(result.Edges, node.ID) {
		t.Fatalf("expected EdgeEmits to %q", node.ID)
	}
}

func TestCSharpPubSubSubscriberUsesListensOn(t *testing.T) {
	src := []byte(`class Consumer {
    void Subscribe() { KafkaConsumer.Subscribe("orders.created"); }
}`)
	result, err := NewCSharpExtractor().Extract("Consumer.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeListensOn && edge.Meta[basetypes.MetaRole] == basetypes.PubSubRoleSubscribe {
			return
		}
	}
	t.Fatal("expected subscriber EdgeListensOn")
}

func findCSharpPubSubNode(nodes []*basetypes.Node, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Name == name {
			return node
		}
	}
	return nil
}

func hasCSharpPubSubEdgeTo(edges []*basetypes.Edge, to string) bool {
	for _, edge := range edges {
		if edge != nil && edge.Kind == basetypes.EdgeEmits && edge.To == to {
			return true
		}
	}
	return false
}
