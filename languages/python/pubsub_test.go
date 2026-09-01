package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyPubsubEmitWithoutImport(t *testing.T) {
	src := []byte(`class Handler:
    def handle(self):
        self.emit("user.login", data)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("handler.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits || e.Kind == basetypes.EdgeListensOn {
			t.Fatalf("expected no pubsub edges without import, got %s (%s)", e.Kind, e.Meta[basetypes.MetaTopic])
		}
	}
}

func TestPyPubsubEmitWithImport(t *testing.T) {
	src := []byte(`from redis import Redis

class Handler:
    def handle(self):
        self.emit("user.login", data)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("handler.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits && strings.Contains(e.To, "user.login") {
			found = true
			transport, _ := e.Meta[basetypes.MetaTransport].(string)
			if transport != "redis" {
				t.Fatalf("expected transport 'redis', got %s", transport)
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeEmits for user.login with redis import")
	}
}

func TestPyPubsubStrongMethodWithoutImport(t *testing.T) {
	src := []byte(`class Worker:
    def run(self):
        self.basic_publish("task.queue", body)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("worker.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits && strings.Contains(e.To, "task.queue") {
			found = true
			transport, _ := e.Meta[basetypes.MetaTransport].(string)
			if transport != "rabbitmq" {
				t.Fatalf("expected transport 'rabbitmq' for basic_publish, got %s", transport)
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeEmits for basic_publish even without import (strong method)")
	}
}

func TestPyPubsubNatsImportGatesWeak(t *testing.T) {
	src := []byte(`import nats

class Worker:
    def run(self):
        self.publish("updates")
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("worker.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits && strings.Contains(e.To, "updates") {
			found = true
			transport, _ := e.Meta[basetypes.MetaTransport].(string)
			if transport != "nats" {
				t.Fatalf("expected transport 'nats' for publish with nats import, got %s", transport)
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeEmits for publish() with nats import")
	}
}

func TestPyPubsubPikaImportGatesWeak(t *testing.T) {
	src := []byte(`import pika

class Worker:
    def run(self):
        self.send("alert.queue", body)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("worker.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits && strings.Contains(e.To, "alert.queue") {
			found = true
			transport, _ := e.Meta[basetypes.MetaTransport].(string)
			if transport != "rabbitmq" {
				t.Fatalf("expected transport 'rabbitmq' for send with pika import, got %s", transport)
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeEmits for send() with pika import")
	}
}

func TestPyPubsubUnsubscribeAndFlushDoNotCreateFacts(t *testing.T) {
	src := []byte(`import nats

class Worker:
    def run(self):
        self.remove_listener("orders.created", handler)
        self.Flush()
`)
	result, err := NewPythonExtractor().Extract("worker.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits || e.Kind == basetypes.EdgeListensOn {
			t.Fatalf("expected no publish/subscribe fact for unsubscribe or flush, got %s", e.Kind)
		}
	}
}

func TestPyPubsubDeclarationsDoNotCreateFacts(t *testing.T) {
	src := []byte(`import pika

class Worker:
    def setup(self):
        self.queue_declare("orders")
        self.exchange_declare("events")
`)
	result, err := NewPythonExtractor().Extract("worker.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeEmits || e.Kind == basetypes.EdgeListensOn {
			t.Fatalf("expected no publish/subscribe fact for broker declarations, got %s", e.Kind)
		}
	}
}
