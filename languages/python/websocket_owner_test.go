package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonWebSocketCallInsideLambdaKeepsClosureOwner checks callsite ownership.
func TestPythonWebSocketCallInsideLambdaKeepsClosureOwner(t *testing.T) {
	const source = "def make_connector():\n    return lambda: websocket_connect('/upstream')\n"
	result, err := NewPythonExtractor().Extract("websocket_lambda.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID, eventID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaPath] == "/upstream" {
			eventID = node.ID
		}
	}
	if closureID == "" || eventID == "" {
		t.Fatalf("closure=%q websocket event=%q", closureID, eventID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeEmits && edge.To == eventID {
			if edge.From != closureID || edge.SourceCol <= 0 {
				t.Fatalf("websocket edge=%#v, want closure owner and source column", edge)
			}
			return
		}
	}
	t.Fatal("missing websocket call edge")
}

// TestPythonWebSocketRouteInsideLambdaKeepsClosureOwner checks regex callsite ownership.
func TestPythonWebSocketRouteInsideLambdaKeepsClosureOwner(t *testing.T) {
	const source = "def make_connector():\n    return lambda: websocket('/upstream')\n"
	result, err := NewPythonExtractor().Extract("websocket_route_lambda.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID, eventID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaPath] == "/upstream" {
			eventID = node.ID
		}
	}
	if closureID == "" || eventID == "" {
		t.Fatalf("closure=%q websocket event=%q", closureID, eventID)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeEmits && edge.To == eventID {
			if edge.From != closureID || edge.SourceCol <= 0 {
				t.Fatalf("websocket edge=%#v, want closure owner and source column", edge)
			}
			return
		}
	}
	t.Fatal("missing websocket call edge")
}

// TestPythonFastAPIWebSocketDecoratorInsideFunctionKeepsRegistrationOwner checks decorator scope.
func TestPythonFastAPIWebSocketDecoratorInsideFunctionKeepsRegistrationOwner(t *testing.T) {
	const source = "def register():\n    @app.websocket('/ws')\n    async def endpoint(socket):\n        pass\n"
	result, err := NewPythonExtractor().Extract("fastapi_websocket_owner.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var registerID, eventID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "register" {
			registerID = node.ID
		}
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkFastAPI {
			eventID = node.ID
		}
	}
	if registerID == "" || eventID == "" {
		t.Fatalf("register=%q websocket event=%q", registerID, eventID)
	}
	for _, edge := range result.Edges {
		if edge.To == eventID && edge.Kind == basetypes.EdgeEmits {
			if edge.From != registerID || edge.SourceCol <= 0 {
				t.Fatalf("FastAPI registration edge=%#v, want enclosing function and source column", edge)
			}
			return
		}
	}
	t.Fatal("missing FastAPI registration edge")
}
