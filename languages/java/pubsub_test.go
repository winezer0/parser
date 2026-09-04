package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJavaPubSubSeparatesPublisherAndSubscriberRoles(t *testing.T) {
	source := []byte(`class Messaging {
    void publish() { kafkaTemplate.send("orders.created", payload); }
    void subscribe() { KafkaConsumer.subscribe("orders.created"); }
}`)
	result, err := NewJavaExtractor().Extract("Messaging.java", source, nil)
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
