package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCSharpHTTPCallSemanticsRequireTypedReceiver(t *testing.T) {
	const source = `class HttpResponse { void WriteAsync(string value) {} }
class Controller { void Ok(string value) {} }
class ModelBinder { void Bind(string value) {} }
class HttpClient { void GetAsync(string value) {} }
class Fake { void WriteAsync(string value) {} void Ok(string value) {} void Bind(string value) {} void GetAsync(string value) {} }
class Use {
    void Run(HttpResponse response, Controller controller, ModelBinder binder, HttpClient client, Fake fake, string value) {
        response.WriteAsync(value);
        controller.Ok(value);
        binder.Bind(value);
        client.GetAsync(value);
        fake.WriteAsync(value);
        fake.Ok(value);
        fake.Bind(value);
        fake.GetAsync(value);
    }
}
class Plain { void Ok(string value) {} void Run(string value) { Ok(value); } }
class ControllerBase { void Ok(string value) {} void Run(string value) { Ok(value); } }`
	result, err := NewCSharpExtractor().Extract("http.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{
		8: "response_encode", 9: "response_encode", 10: "request_binding", 11: "http_client",
		12: "", 13: "", 14: "", 15: "",
		18: "", 19: "response_encode",
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		expected, ok := want[edge.Line]
		if !ok {
			continue
		}
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if category != expected {
			t.Errorf("line %d category=%q, want %q", edge.Line, category, expected)
		}
		seen[edge.Line] = true
	}
	if len(seen) != len(want) {
		t.Fatalf("classified call lines=%v, want %v", seen, want)
	}
}
