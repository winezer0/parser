package rust

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestRustPubSubTopicUsesResolvedEventID(t *testing.T) {
	src := []byte(`fn publish() {
    kafka.publish("orders.created");
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("producer.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	node := findRustPubSubNode(result.Nodes, "orders.created")
	if node == nil {
		t.Fatal("expected pubsub KindEvent node")
	}
	if strings.HasPrefix(node.ID, "UNRS::") {
		t.Fatalf("expected resolved event node ID, got %q", node.ID)
	}
	if node.StartLine != 2 || node.EndLine != 2 {
		t.Fatalf("event node location = %d-%d, want 2-2", node.StartLine, node.EndLine)
	}
	if !hasRustPubSubEdgeTo(result.Edges, node.ID) {
		t.Fatalf("expected EdgeEmits to %q", node.ID)
	}
}

func TestRustPubSubSubscriberUsesListensOn(t *testing.T) {
	src := []byte(`fn subscribe() {
    kafka.subscribe("orders.created");
}`)
	result, err := NewRustExtractor().Extract("consumer.rs", src, nil)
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

func findRustPubSubNode(nodes []*basetypes.Node, name string) *basetypes.Node {
	for _, node := range nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Name == name {
			return node
		}
	}
	return nil
}

func hasRustPubSubEdgeTo(edges []*basetypes.Edge, to string) bool {
	for _, edge := range edges {
		if edge != nil && edge.Kind == basetypes.EdgeEmits && edge.To == to {
			return true
		}
	}
	return false
}
