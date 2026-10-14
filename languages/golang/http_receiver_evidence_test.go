package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestGoHTTPClientRequiresImportedPackage rejects name-only client evidence.
func TestGoHTTPClientRequiresImportedPackage(t *testing.T) {
	src := []byte(`package p
import web "net/http"
type FakeClient struct{}
func (FakeClient) Get(string) {}
func run(fakeClient FakeClient, url string) {
    fakeClient.Get(url)
    web.Get(url)
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.options).Extract("HTTP.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line < 6 || edge.Line > 7 {
					continue
				}
				seen[edge.Line] = true
				category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
				if edge.Line == 6 && category != "" {
					t.Errorf("fake category=%q", category)
				}
				if edge.Line == 7 && category != semanticHTTPClient {
					t.Errorf("net/http category=%q", category)
				}
			}
			if !seen[6] || !seen[7] {
				t.Fatalf("arguments=%v", seen)
			}
		})
	}
}

// TestGoTypedHTTPClientReceivers checks receiver type evidence for HTTP client methods.
func TestGoTypedHTTPClientReceivers(t *testing.T) {
	src := []byte(`package p
import "net/http"
func run(client http.Client, req *http.Request, url string) {
    client.Get(url)
    client.Do(req)
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.options).Extract("HTTPClient.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 && edge.Line != 5 {
					continue
				}
				seen[edge.Line] = true
				if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != semanticHTTPClient {
					t.Errorf("line %d category=%q", edge.Line, category)
				}
			}
			if !seen[4] || !seen[5] {
				t.Fatalf("arguments=%v", seen)
			}
		})
	}
}

// TestGoDefaultHTTPClientReceiver checks the standard-library default client receiver.
func TestGoDefaultHTTPClientReceiver(t *testing.T) {
	src := []byte(`package p
import "net/http"
func run(url string) {
    http.DefaultClient.Get(url)
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.options).Extract("HTTPDefault.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 {
					continue
				}
				if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != semanticHTTPClient {
					t.Fatalf("category=%q", category)
				}
				return
			}
			t.Fatal("missing default client call argument")
		})
	}
}

// TestGoHeaderGetRequiresRequestReceiver checks header semantics require net/http request evidence.
func TestGoHeaderGetRequiresRequestReceiver(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeHeader struct{}
func (FakeHeader) Get(string) string { return "" }
type Fake struct{ Header FakeHeader }
func run(fake Fake, req *http.Request, key string) {
    fake.Header.Get(key)
    req.Header.Get(key)
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.options).Extract("HeaderEvidence.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 7 && edge.Line != 8 {
					continue
				}
				seen[edge.Line], _ = edge.Meta[basetypes.MetaSemanticCategory].(string)
			}
			if seen[7] != "" || seen[8] != semanticHeaderValue {
				t.Fatalf("categories=%v", seen)
			}
		})
	}
}

// TestGoQueryGetRequiresRequestReceiver checks query semantics require net/http request evidence.
func TestGoQueryGetRequiresRequestReceiver(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeQuery struct{}
func (FakeQuery) Get(string) string { return "" }
type FakeURL struct{}
func (FakeURL) Query() FakeQuery { return FakeQuery{} }
type Fake struct{ URL FakeURL }
func run(fake Fake, req *http.Request, key string) {
    fake.URL.Query().Get(key)
    req.URL.Query().Get(key)
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.options).Extract("QueryEvidence.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 9 && edge.Line != 10 {
					continue
				}
				seen[edge.Line], _ = edge.Meta[basetypes.MetaSemanticCategory].(string)
			}
			if seen[9] != "" || seen[10] != semanticQueryGet {
				t.Fatalf("categories=%v", seen)
			}
		})
	}
}

// TestGoRequestAccessorsRequireRequestReceiver checks standard request accessors reject same-named local methods.
func TestGoRequestAccessorsRequireRequestReceiver(t *testing.T) {
	src := []byte(`package p
import "net/http"
type Fake struct{}
func (Fake) FormValue(string) string { return "" }
func (Fake) PathValue(string) string { return "" }
func run(fake Fake, req *http.Request, key string) {
    fake.FormValue(key)
    req.FormValue(key)
    fake.PathValue(key)
    req.PathValue(key)
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(mode.options).Extract("RequestAccessors.go", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line < 7 || edge.Line > 10 {
					continue
				}
				seen[edge.Line], _ = edge.Meta[basetypes.MetaSemanticCategory].(string)
			}
			if seen[7] != "" || seen[8] != semanticFormValue || seen[9] != "" || seen[10] != semanticPathValue {
				t.Fatalf("categories=%v", seen)
			}
		})
	}
}

// TestGoHTTPImportAliasShadowingStopsPackageEvidence checks local binding precedence.
func TestGoHTTPImportAliasShadowingStopsPackageEvidence(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeClient struct{}
func (FakeClient) Get(string) {}
func run(fake FakeClient, url string) {
    http.Get(url)
    http := fake
    http.Get(url)
    _ = http
}`)
	result, err := NewGoExtractor().Extract("ShadowHTTP.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 6 && edge.Line != 8 {
			continue
		}
		seen[edge.Line] = true
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if edge.Line == 6 && category != semanticHTTPClient {
			t.Errorf("import call category=%q", category)
		}
		if edge.Line == 8 && category != "" {
			t.Errorf("shadowed call category=%q", category)
		}
	}
	if !seen[6] || !seen[8] {
		t.Fatalf("arguments=%v", seen)
	}
}

// TestGoHTTPImportAliasRestoredAfterInnerBlock checks scope exit.
func TestGoHTTPImportAliasRestoredAfterInnerBlock(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeClient struct{}
func (FakeClient) Get(string) {}
func run(fake FakeClient, url string) {
    { http := fake; http.Get(url) }
    http.Get(url)
}`)
	result, err := NewGoExtractor().Extract("InnerHTTP.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 6 && edge.Line != 7 {
			continue
		}
		seen[edge.Line] = true
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if edge.Line == 6 && category != "" {
			t.Errorf("inner local category=%q", category)
		}
		if edge.Line == 7 && category != semanticHTTPClient {
			t.Errorf("restored import category=%q", category)
		}
	}
	if !seen[6] || !seen[7] {
		t.Fatalf("arguments=%v", seen)
	}
}

// TestGoHTTPImportAliasShadowingGroupedParameter checks grouped parameter bindings shadow an import alias.
func TestGoHTTPImportAliasShadowingGroupedParameter(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeClient struct{}
func (FakeClient) Get(string) {}
func run(http, fake FakeClient, url string) {
    http.Get(url)
    _ = fake
}`)
	result, err := NewGoExtractor().Extract("GroupedParameterHTTP.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 6 {
			continue
		}
		if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != "" {
			t.Fatalf("grouped parameter shadow category=%q", category)
		}
		return
	}
	t.Fatal("missing grouped parameter call argument")
}

// TestGoHTTPImportAliasShadowingVarDeclaration checks var declarations shadow an import alias.
func TestGoHTTPImportAliasShadowingVarDeclaration(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeClient struct{}
func (FakeClient) Get(string) {}
func run(url string) {
    var http FakeClient
    http.Get(url)
}`)
	result, err := NewGoExtractor().Extract("VarHTTP.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 7 {
			continue
		}
		if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != "" {
			t.Fatalf("var shadow category=%q", category)
		}
		return
	}
	t.Fatal("missing var declaration call argument")
}

// TestGoHTTPImportAliasShadowingGroupedVarDeclaration checks every name in a var declaration shadows an import alias.
func TestGoHTTPImportAliasShadowingGroupedVarDeclaration(t *testing.T) {
	src := []byte(`package p
import "net/http"
type FakeClient struct{}
func (FakeClient) Get(string) {}
func run(url string) {
    var other, http FakeClient
    http.Get(url)
    _ = other
}`)
	result, err := NewGoExtractor().Extract("GroupedVarHTTP.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 7 {
			continue
		}
		if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != "" {
			t.Fatalf("grouped var shadow category=%q", category)
		}
		return
	}
	t.Fatal("missing grouped var declaration call argument")
}
