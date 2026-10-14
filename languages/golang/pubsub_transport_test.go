package golang

import "testing"

// TestDetectPubSubTransportMapsSupportedMethods verifies protocol-specific pub/sub evidence.
func TestDetectPubSubTransportMapsSupportedMethods(t *testing.T) {
	for _, test := range []struct {
		method string
		want   string
	}{
		{"Publish", "nats"},
		{"Subscribe", "nats"},
		{"QueueSubscribe", "nats"},
		{"SubscribeSync", "nats"},
		{"ChanSubscribe", "nats"},
		{"PublishMsg", "nats"},
		{"PublishRequest", "nats"},
		{"WriteMessages", "kafka"},
		{"SendMessage", "kafka"},
		{"SendMessages", "kafka"},
		{"Produce", "kafka"},
		{"PSubscribe", "redis"},
		{"psubscribe", "redis"},
		{"SubscribeTopics", "rabbitmq"},
		{"Unknown", "unknown"},
	} {
		t.Run(test.method, func(t *testing.T) {
			if got := detectPubSubTransport(test.method); got != test.want {
				t.Fatalf("transport=%q, want %q", got, test.want)
			}
		})
	}
}

// TestGoPubSubRawStringTopicPreservesTopic verifies raw string literals are valid topic evidence.
func TestGoPubSubRawStringTopicPreservesTopic(t *testing.T) {
	const source = "package sample\nfunc publish(nc interface{ Publish(string) }) { nc.Publish(`audit.created`) }"
	result, err := NewGoExtractor().Extract("pubsub-raw.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Name == "audit.created" {
			return
		}
	}
	t.Fatal("missing raw-string topic event")
}
