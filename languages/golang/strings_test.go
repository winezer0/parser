package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoStrings_MetricDetection(t *testing.T) {
	src := []byte(`package foo

func TrackMetric(client interface{}) {
	client.Increment("page.views")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	strings := nodesOfKind(result.Nodes, basetypes.KindString)
	if len(strings) == 0 {
		t.Fatal("expected KindString node")
	}

	found := false
	for _, n := range strings {
		if n.Name == "page.views" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected string value 'page.views'")
	}
}

func TestGoStrings_ErrorMessageDetection(t *testing.T) {
	src := []byte(`package foo

import "errors"

func Process() error {
	return errors.New("user not found")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	strings := nodesOfKind(result.Nodes, basetypes.KindString)
	if len(strings) == 0 {
		t.Fatal("expected KindString node")
	}

	found := false
	for _, n := range strings {
		if n.Name == "user not found" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected string value 'user not found'")
	}
}

func TestGoStrings_RouteDetection(t *testing.T) {
	src := []byte(`package foo

import "net/http"

func SetupRouter() {
	http.HandleFunc("/users", handler)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	strings := nodesOfKind(result.Nodes, basetypes.KindString)
	if len(strings) == 0 {
		t.Fatal("expected KindString node")
	}

	found := false
	for _, n := range strings {
		if n.Name == "/users" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected string value '/users'")
	}
}

func TestGoStrings_NonRouteIgnored(t *testing.T) {
	src := []byte(`package foo

func Process(key string) {
	fmt.Println(key)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	strings := nodesOfKind(result.Nodes, basetypes.KindString)
	if len(strings) > 0 {
		t.Errorf("expected no KindString nodes, got %d", len(strings))
	}
}

func TestGoStrings_ContextMeta(t *testing.T) {
	src := []byte(`package foo

func Track(client interface{}) {
	client.Increment("api.calls")
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	strings := nodesOfKind(result.Nodes, basetypes.KindString)
	if len(strings) == 0 {
		t.Fatal("expected KindString node")
	}

	if strings[0].Meta == nil {
		t.Fatal("expected Meta on KindString node")
	}
	if ctx, ok := strings[0].Meta[basetypes.MetaContext].(string); !ok || ctx != "metric" {
		t.Errorf("expected context 'metric', got %v", strings[0].Meta[basetypes.MetaContext])
	}
}

func TestGoStrings_EmitsEdgeMeta(t *testing.T) {
	src := []byte(`package foo

func Track(client interface{}) {
	client.Increment("api.calls")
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
	if method, ok := emits[0].Meta[basetypes.MetaMethod].(string); !ok || method != "Increment" {
		t.Errorf("expected method 'Increment', got %v", emits[0].Meta[basetypes.MetaMethod])
	}
}

func TestGoStrings_StringNodeID(t *testing.T) {
	result := goStringNodeID("metric", "api.calls", nil)
	expected := basetypes.ToNode{NodeKind: basetypes.KindString, Language: "metric", Name: "api.calls", IsResolved: true}.ToNodeID()
	if result != expected {
		t.Errorf("goStringNodeID('metric', 'api.calls') = %q, want %q", result, expected)
	}
}

func TestGoStrings_LongValueHashed(t *testing.T) {
	longValue := "this is a very long string that exceeds 200 characters " + strings.Repeat("x", 200)
	result := goStringNodeID("metric", longValue, nil)
	if len(result) > 120 {
		t.Errorf("long value ID should be hashed, got length %d", len(result))
	}
}
