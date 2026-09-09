package jsts

import "testing"

func TestDetectJSRealtime_WebSocket(t *testing.T) {
	src := []byte(`function connect() {
    const ws = new WebSocket("wss://example.com/ws");
}`)
	events := DetectJSRealtimeEvents(src)
	if len(events) == 0 {
		t.Fatal("expected WebSocket event")
	}
	if events[0].Transport != TransportWebSocket {
		t.Fatalf("expected websocket transport, got %s", events[0].Transport)
	}
	if events[0].Topic != "wss://example.com/ws" {
		t.Fatalf("expected wss://example.com/ws, got %s", events[0].Topic)
	}
}

func TestDetectJSRealtime_EventSource(t *testing.T) {
	src := []byte(`const es = new EventSource("/api/events");`)
	events := DetectJSRealtimeEvents(src)
	if len(events) == 0 {
		t.Fatal("expected EventSource event")
	}
	if events[0].Transport != TransportSSE {
		t.Fatalf("expected sse transport, got %s", events[0].Transport)
	}
}

func TestDetectJSRealtime_NoMatch(t *testing.T) {
	src := []byte(`const x = 42;`)
	events := DetectJSRealtimeEvents(src)
	if len(events) != 0 {
		t.Fatal("expected no realtime events")
	}
}
