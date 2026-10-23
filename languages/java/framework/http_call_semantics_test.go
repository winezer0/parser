package framework_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
	javaframework "github.com/winezer0/parser/languages/java/framework"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaHTTPCallSemanticCategories checks request, response, and client call evidence.
func TestJavaHTTPCallSemanticCategories(t *testing.T) {
	src := []byte(`import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.web.client.RestTemplate;
import org.springframework.http.ResponseEntity;
class Handler {
 Object run(HttpServletRequest request, HttpServletResponse response, RestTemplate restTemplate) {
  String header = request.getHeader("X-Trace");
  Object body = request.getInputStream();
  response.setStatus(202);
  Object remote = restTemplate.getForObject("/upstream", Object.class);
  return ResponseEntity.ok(remote);
 }
}`)
	result, err := java.NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("Handler.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{javaframework.SemanticQueryGet: false, javaframework.SemanticRequestBinding: false, javaframework.SemanticResponseEncode: false, javaframework.SemanticHTTPClient: false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Meta == nil {
			continue
		}
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if _, ok := want[category]; ok {
			want[category] = true
		}
	}
	for category, found := range want {
		if !found {
			t.Errorf("missing HTTP category %q", category)
		}
	}
}

// TestJavaHTTPCallRejectsNameLookalikes checks that names alone do not prove HTTP semantics.
func TestJavaHTTPCallRejectsNameLookalikes(t *testing.T) {
	src := []byte(`class RequestCache { String getHeader(String key) { return key; } }
class ResponseBuilder { void setStatus(int value) {} }
class FakeRestTemplate { Object getForObject(String path, Class<?> type) { return null; } }
class Handler {
 void setStatus(int value) {}
 Object run(RequestCache requestCache, ResponseBuilder responseBuilder, FakeRestTemplate fakeRestTemplate) {
  String a = requestCache.getHeader("X");
  responseBuilder.setStatus(202);
  setStatus(201);
  return fakeRestTemplate.getForObject("/x", Object.class);
 }
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := java.NewJavaExtractorWithOptions(mode.opts).Extract("Handler.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf || edge.Line < 7 || edge.Line > 10 {
					continue
				}
				seen[edge.Line] = true
				if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category != "" {
					t.Errorf("ordinary call at line %d classified as %q: %#v", edge.Line, category, edge)
				}
			}
			for _, line := range []int{7, 8, 9, 10} {
				if !seen[line] {
					t.Errorf("missing ordinary call at line %d", line)
				}
			}
		})
	}
}

// TestJavaResponseBuilderRequiresReceiverEvidence rejects same-name ordinary calls.
func TestJavaResponseBuilderRequiresReceiverEvidence(t *testing.T) {
	src := []byte(`import org.springframework.http.ResponseEntity;
class Handler {
 Object run(Worker worker) {
  Object a = worker.ok();
  Object b = worker.status();
  Object c = worker.body();
  return ResponseEntity.status(202).body("done");
 }
}`)
	result, err := java.NewJavaExtractor().Extract("Handler.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seenResponse := map[int]bool{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Meta[basetypes.MetaSemanticCategory] != javaframework.SemanticResponseEncode {
			continue
		}
		if edge.Line < 7 {
			t.Errorf("ordinary call at line %d classified as response: %#v", edge.Line, edge)
		}
		if edge.Line == 7 {
			seenResponse[edge.Line] = true
		}
	}
	if !seenResponse[7] {
		t.Error("missing ResponseEntity builder evidence")
	}
}

// TestJavaResponseBuilderRejectsSameNamedLocalType checks import provenance.
func TestJavaResponseBuilderRejectsSameNamedLocalType(t *testing.T) {
	src := []byte(`class ResponseEntity { static Object ok(Object value) { return value; } }
class Handler { Object run(Object value) { return ResponseEntity.ok(value); } }`)
	result, err := java.NewJavaExtractor().Extract("Handler.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, edge := range result.Edges {
		if edge == nil || edge.Line != 2 || edge.Kind != basetypes.EdgeArgOf {
			continue
		}
		seen = true
		if edge.Meta[basetypes.MetaSemanticCategory] == javaframework.SemanticResponseEncode {
			t.Errorf("local ResponseEntity was classified as Spring response: %#v", edge)
		}
	}
	if !seen {
		t.Fatal("missing same-named call argument")
	}
}

// TestJavaResponseBuilderRespectsValueShadows rejects an imported type hidden by values.
func TestJavaResponseBuilderRespectsValueShadows(t *testing.T) {
	src := []byte(`import org.springframework.http.ResponseEntity;
class Worker { Object ok(Object value) { return value; } }
class Handler {
 Worker ResponseEntity;
 Object fromParam(Worker ResponseEntity, Object value) { return ResponseEntity.ok(value); }
 Object fromField(Object value) { return ResponseEntity.ok(value); }
 Object fromLocal(Object value) { Worker ResponseEntity = new Worker(); return ResponseEntity.ok(value); }
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
		{name: "full_only", opts: fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := java.NewJavaExtractorWithOptions(mode.opts).Extract("Handler.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]bool{5: false, 6: false, 7: false}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf {
					continue
				}
				if _, ok := seen[edge.Line]; !ok {
					continue
				}
				seen[edge.Line] = true
				if edge.Meta[basetypes.MetaSemanticCategory] == javaframework.SemanticResponseEncode {
					t.Errorf("shadowed value at line %d classified as Spring response", edge.Line)
				}
			}
			for line, found := range seen {
				if !found {
					t.Errorf("missing argument edge at line %d", line)
				}
			}
		})
	}
}
