package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonPubSubKeywordTopics checks literal keyword topics and rejects dynamic topics.
func TestPythonPubSubKeywordTopics(t *testing.T) {
	const source = "def publish(ch, key):\n    ch.basic_publish(exchange='events', routing_key='jobs.created', body='payload')\n    ch.basic_publish(exchange='events', routing_key=key, body='payload')\n    ch.basic_publish(exchange='events', routing_key=f'jobs.{key}', body='payload')\n    ch.basic_publish(routing_key=('jobs.' 'other'), body='payload')\n"
	result, err := NewPythonExtractor().Extract("topics.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var topics []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeEmits {
			if topic, ok := edge.Meta[basetypes.MetaTopic].(string); ok {
				topics = append(topics, topic)
			}
		}
	}
	if len(topics) != 1 || topics[0] != "jobs.created" {
		t.Fatalf("publish topics = %v, want [jobs.created]", topics)
	}
}

// TestPythonPubSubTransportPrefixes checks transport facts for explicit clients.
func TestPythonPubSubTransportPrefixes(t *testing.T) {
	const source = "def publish():\n    pulsar.send('orders')\n    mqtt.publish('devices')\n    celery.send('tasks')\n"
	result, err := NewPythonExtractor().Extract("transport.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"orders": "pulsar", "devices": "mqtt", "tasks": "celery"}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeEmits {
			continue
		}
		topic, _ := edge.Meta[basetypes.MetaTopic].(string)
		if topic == "" {
			topic = basetypes.ToNodeFromID(edge.To).Name
		}
		if transport, ok := want[topic]; ok {
			if edge.Meta[basetypes.MetaTransport] != transport {
				t.Errorf("%s transport=%v", topic, edge.Meta[basetypes.MetaTransport])
			}
			delete(want, topic)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing transport events %v", want)
	}
}

// TestPythonPubSubNamedTopicFields checks subject and queue argument contracts.
func TestPythonPubSubNamedTopicFields(t *testing.T) {
	const source = "def events():\n    nats.publish(subject='updates')\n    pika.basic_consume(queue='jobs')\n"
	result, err := NewPythonExtractor().Extract("named_topics.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[basetypes.EdgeKind]string{basetypes.EdgeEmits: "updates", basetypes.EdgeListensOn: "jobs"}
	for _, edge := range result.Edges {
		if topic, ok := want[edge.Kind]; ok && basetypes.ToNodeFromID(edge.To).Name == topic {
			delete(want, edge.Kind)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing named topic facts %v", want)
	}
}
