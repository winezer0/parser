package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoPubsub_PublishEvent(t *testing.T) {
	src := []byte(`package foo

func PublishMessage(nc interface{}) {
	nc.Publish("user.events", []byte("data"))
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	found := false
	for _, n := range events {
		if n.Name == "user.events" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected event topic 'user.events'")
	}

	emits := edgesOfKind(result.Edges, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Fatal("expected EdgeEmits edge")
	}
}

func TestGoPubsub_SubscribeEvent(t *testing.T) {
	src := []byte(`package foo

func SubscribeMessage(nc interface{}) {
	nc.Subscribe("user.events", func(msg []byte) {})
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	listens := edgesOfKind(result.Edges, basetypes.EdgeListensOn)
	if len(listens) == 0 {
		t.Fatal("expected EdgeListensOn edge")
	}
}

func TestGoPubsub_NonPubSubIgnored(t *testing.T) {
	src := []byte(`package foo

func Process(data []byte) {
	fmt.Println("hello")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) > 0 {
		t.Errorf("expected no KindEvent nodes, got %d", len(events))
	}
}

func TestGoPubsub_EventMeta(t *testing.T) {
	src := []byte(`package foo

func Publish(nc interface{}) {
	nc.Publish("orders.new", []byte("data"))
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	events := nodesOfKind(result.Nodes, basetypes.KindEvent)
	if len(events) == 0 {
		t.Fatal("expected KindEvent node")
	}

	if events[0].Meta == nil {
		t.Fatal("expected Meta on KindEvent node")
	}
	if role, ok := events[0].Meta[basetypes.MetaRole].(string); !ok || role != basetypes.PubSubRoleUnknown {
		t.Errorf("expected shared event role %q, got %v", basetypes.PubSubRoleUnknown, events[0].Meta[basetypes.MetaRole])
	}
}

func TestGoPubsub_EmitsEdgeMeta(t *testing.T) {
	src := []byte(`package foo

func Publish(nc interface{}) {
	nc.Publish("events.topic", []byte("data"))
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	emits := edgesOfKind(result.Edges, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Fatal("expected EdgeEmits edge")
	}

	if emits[0].Meta == nil {
		t.Fatal("expected Meta on EdgeEmits edge")
	}
	if method, ok := emits[0].Meta[basetypes.MetaMethod].(string); !ok || method != "Publish" {
		t.Errorf("expected method 'Publish', got %v", emits[0].Meta[basetypes.MetaMethod])
	}
	if role, ok := emits[0].Meta[basetypes.MetaRole].(string); !ok || role != basetypes.PubSubRolePublish {
		t.Errorf("expected edge role %q, got %v", basetypes.PubSubRolePublish, emits[0].Meta[basetypes.MetaRole])
	}
}
