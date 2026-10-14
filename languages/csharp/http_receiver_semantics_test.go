package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpHTTPCallSemanticsRequiresReceiverEvidence rejects a name-only HTTP label.
func TestCSharpHTTPCallSemanticsRequiresReceiverEvidence(t *testing.T) {
	src := []byte(`class Fake { public void GetAsync(string value) {} }
class Service {
  void Run(Fake fake, System.Net.Http.HttpClient client, string url) {
    fake.GetAsync(url);
    client.GetAsync(url);
  }
}`)
	for _, tc := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCSharpExtractorWithOptions(tc.options).Extract("Service.cs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seenFake, seenClient := false, false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf {
					continue
				}
				category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
				switch edge.Line {
				case 4:
					seenFake = true
					if category == csSemanticHTTPClient {
						t.Fatalf("fake call marked HTTP: %+v", edge)
					}
				case 5:
					seenClient = true
					if category != csSemanticHTTPClient {
						t.Fatalf("HttpClient call category=%q", category)
					}
				}
			}
			if !seenFake || !seenClient {
				t.Fatalf("arg facts fake=%v client=%v", seenFake, seenClient)
			}
		})
	}
}

// TestCSharpQueryCallRequiresRequestReceiver rejects substring-only labels.
func TestCSharpQueryCallRequiresRequestReceiver(t *testing.T) {
	src := []byte(`class Fake { public void RunQuery(string value) {} public void Query(string value) {} }
class HttpRequest { public void Query(string value) {} }
class Service { void Run(Fake fake, HttpRequest request, string key) {
    fake.RunQuery(key);
    fake.Query(key);
    request.Query(key);
} }`)
	result, err := NewCSharpExtractor().Extract("Query.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line < 4 || edge.Line > 6 {
			continue
		}
		seen[edge.Line] = true
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if edge.Line < 6 && category != "" {
			t.Errorf("fake query at line %d classified %q", edge.Line, category)
		}
		if edge.Line == 6 && category != csSemanticQueryGet {
			t.Errorf("request query classified %q", category)
		}
	}
	if len(seen) != 3 {
		t.Fatalf("query arguments=%v", seen)
	}
}

// TestCSharpResponseCallRequiresReceiver rejects ordinary same-name methods.
func TestCSharpResponseCallRequiresReceiver(t *testing.T) {
	src := []byte(`class Fake { public void WriteAsync(string value) {} public void Ok(string value) {} }
class HttpResponse { public void WriteAsync(string value) {} }
class ControllerBase { public void Ok(string value) {} }
class Service { void Run(Fake fake, HttpResponse response, ControllerBase controller, string value) {
    fake.WriteAsync(value);
    fake.Ok(value);
    response.WriteAsync(value);
    controller.Ok(value);
} }`)
	result, err := NewCSharpExtractor().Extract("Response.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line < 5 || edge.Line > 8 {
			continue
		}
		seen[edge.Line] = true
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if edge.Line <= 6 && category != "" {
			t.Errorf("fake response line %d category=%q", edge.Line, category)
		}
		if edge.Line >= 7 && category != csSemanticResponseEncode {
			t.Errorf("response line %d category=%q", edge.Line, category)
		}
	}
	if len(seen) != 4 {
		t.Fatalf("response arguments=%v", seen)
	}
}

// TestCSharpBindingCallRequiresReceiver rejects ordinary same-name binders.
func TestCSharpBindingCallRequiresReceiver(t *testing.T) {
	src := []byte(`class Fake { public void Bind(string value) {} public void TryParse(string value) {} }
class ModelBinder { public void Bind(string value) {} }
class Service { void Run(Fake fake, ModelBinder binder, string value) {
    fake.Bind(value);
    fake.TryParse(value);
    binder.Bind(value);
} }`)
	result, err := NewCSharpExtractor().Extract("Bind.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line < 4 || edge.Line > 6 {
			continue
		}
		seen[edge.Line] = true
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if edge.Line < 6 && category != "" {
			t.Errorf("fake line %d category=%q", edge.Line, category)
		}
		if edge.Line == 6 && category != csSemanticRequestBinding {
			t.Errorf("binder category=%q", category)
		}
	}
	if len(seen) != 3 {
		t.Fatalf("arguments=%v", seen)
	}
}
