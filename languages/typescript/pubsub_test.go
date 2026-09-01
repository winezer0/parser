package typescript

import (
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

func assertTSPubSubRoleEdge(t *testing.T, edges []*basetypes.Edge, kind basetypes.EdgeKind, role string) {
	t.Helper()
	for _, edge := range edges {
		if edge != nil && edge.Kind == kind && edge.Meta[basetypes.MetaRole] == role {
			return
		}
	}
	t.Fatalf("missing %s edge with role %q", kind, role)
}
