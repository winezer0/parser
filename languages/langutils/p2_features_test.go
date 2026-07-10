package langutils

import (
	"testing"
)

func TestJSStoreFactoryCallNames(t *testing.T) {
	expected := []string{"create", "createStore", "configureStore", "createSlice", "defineStore", "makeAutoObservable", "makeObservable", "observable"}
	for _, name := range expected {
		if !jsStoreFactoryCallNames[name] {
			t.Errorf("expected %q to be a store factory call name", name)
		}
	}
}

func TestJSIsStoreOptionKey(t *testing.T) {
	if !JSIsStoreOptionKey("actions") {
		t.Error("expected 'actions' to be a store option key")
	}
	if !JSIsStoreOptionKey("reducers") {
		t.Error("expected 'reducers' to be a store option key")
	}
	if JSIsStoreOptionKey("data") {
		t.Error("expected 'data' not to be a store option key")
	}
}

func TestJSParseGetStateChain(t *testing.T) {
	binding, ok := JSParseGetStateChain("useStore.getState()")
	if !ok || binding != "useStore" {
		t.Fatalf("expected useStore, got %q", binding)
	}

	_, ok = JSParseGetStateChain("foo.bar()")
	if ok {
		t.Fatal("expected false for non-getState chain")
	}
}

func TestComponentRefName_PascalCase(t *testing.T) {
	if got := ComponentRefName("MyButton"); got != "MyButton" {
		t.Fatalf("expected MyButton, got %q", got)
	}
}

func TestComponentRefName_KebabCase(t *testing.T) {
	if got := ComponentRefName("my-button"); got != "MyButton" {
		t.Fatalf("expected MyButton, got %q", got)
	}
}

func TestComponentRefName_MultiHyphen(t *testing.T) {
	if got := ComponentRefName("my-custom-button"); got != "MyCustomButton" {
		t.Fatalf("expected MyCustomButton, got %q", got)
	}
}

func TestComponentRefName_Empty(t *testing.T) {
	if got := ComponentRefName(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestIsComponentTagName_PascalCase(t *testing.T) {
	if !isComponentTagName("MyComponent") {
		t.Error("expected true for PascalCase")
	}
}

func TestIsComponentTagName_KebabCase(t *testing.T) {
	if !isComponentTagName("my-component") {
		t.Error("expected true for kebab-case")
	}
}

func TestIsComponentTagName_HTML(t *testing.T) {
	if isComponentTagName("div") {
		t.Error("expected false for HTML element")
	}
}

func TestIsComponentTagName_SvelteSpecial(t *testing.T) {
	if isComponentTagName("svelte:self") {
		t.Error("expected false for svelte: special element")
	}
}

func TestIsComponentTagName_AstroSpecial(t *testing.T) {
	if isComponentTagName("astro:image") {
		t.Error("expected false for astro: special element")
	}
}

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


