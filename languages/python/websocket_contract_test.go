package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonWebSocketFormsChecksRoutes checks Django path and re_path alongside a client call.
func TestPythonWebSocketFormsChecksRoutes(t *testing.T) {
	const source = "from channels.routing import URLRouter\nwebsocket_urlpatterns = [\n    path('ws/rooms', Rooms.as_asgi()),\n    re_path(r'^ws/events$', Events.as_asgi()),\n]\ndef client():\n    websocket('/upstream')\n"
	result, err := NewPythonExtractor().Extract("ws_routes.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"ws/rooms": 3, "^ws/events$": 4, "/upstream": 7}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaEventKind] != basetypes.EventKindWebSocket {
			continue
		}
		path, _ := node.Meta[basetypes.MetaPath].(string)
		line, ok := want[path]
		if !ok || node.StartLine != line {
			t.Errorf("websocket path=%q line=%d", path, node.StartLine)
		}
		delete(want, path)
	}
	if len(want) != 0 {
		t.Errorf("missing websocket paths: %v", want)
	}
}
