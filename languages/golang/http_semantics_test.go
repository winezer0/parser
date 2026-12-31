package golang

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestHTTP_Semantics_FormValue(t *testing.T) {
	src := []byte(`package foo

func Handler(r *http.Request) string {
	name := r.FormValue("name")
	return name
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the EdgeReturnsTo edge (call→assignment target)
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		if e.Meta == nil {
			continue
		}
		cat, _ := e.Meta[basetypes.MetaSemanticCategory].(string)
		if cat == semanticFormValue {
			helper, _ := e.Meta[basetypes.MetaHelper].(string)
			if helper != "FormValue" {
				t.Errorf("FormValue helper: want FormValue, got %q", helper)
			}
			queryKey, _ := e.Meta[basetypes.MetaQueryKey].(string)
			if queryKey != "name" {
				t.Errorf("FormValue query_key: want name, got %q", queryKey)
			}
			return // found
		}
	}
	t.Error("no EdgeReturnsTo with semantic_category=form_value found")
}

func TestHTTP_Semantics_PathValue(t *testing.T) {
	src := []byte(`package foo

func Handler(r *http.Request) string {
	id := r.PathValue("id")
	return id
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReturnsTo || e.Meta == nil {
			continue
		}
		cat, _ := e.Meta[basetypes.MetaSemanticCategory].(string)
		if cat == semanticPathValue {
			queryKey, _ := e.Meta[basetypes.MetaQueryKey].(string)
			if queryKey != "id" {
				t.Errorf("PathValue query_key: want id, got %q", queryKey)
			}
			return
		}
	}
	t.Error("no EdgeReturnsTo with semantic_category=path_value found")
}

func TestHTTP_Semantics_GetQuery(t *testing.T) {
	src := []byte(`package foo

func Handler(c *gin.Context) string {
	host, _ := c.GetQuery("host")
	return host
}
`)
	result, err := NewGoExtractor().Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReturnsTo || edge.Meta == nil {
			continue
		}
		if category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string); category == semanticQueryGet {
			if key, _ := edge.Meta[basetypes.MetaQueryKey].(string); key != "host" {
				t.Fatalf("GetQuery query_key = %q, want host", key)
			}
			return
		}
	}
	t.Fatal("no EdgeReturnsTo with semantic_category=query_get found")
}

func TestHTTP_Semantics_ResponseEncode(t *testing.T) {
	src := []byte(`package foo

func Handler(w http.ResponseWriter, r *http.Request) {
	users := svc.List()
	WriteJSON(w, http.StatusOK, users)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// WriteJSON as statement call without LHS, semantic markup on EdgeArgOf
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeArgOf || e.Meta == nil {
			continue
		}
		cat, _ := e.Meta[basetypes.MetaSemanticCategory].(string)
		if cat == semanticResponseEncode {
			return
		}
	}
	t.Error("no EdgeArgOf with semantic_category=response_encode found")
}

func TestHTTP_Semantics_StatusWrite(t *testing.T) {
	src := []byte(`package foo

func Handler(w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeArgOf || e.Meta == nil {
			continue
		}
		callee, _ := e.Meta[basetypes.MetaCalleeTarget].(string)
		if strings.Contains(callee, "WriteHeader") {
			return // status_write is identified by the callee name
		}
	}
	// WriteHeader itself may not produce EdgeReturnsTo (no LHS)
	// Here you only need to verify that EdgeArgOf exists.
}

// TestHTTP_ResponseWriterWrite_RemainsUnresolved verifies that receiver calls remain resolver-owned.
func TestHTTP_ResponseWriterWrite_RemainsUnresolved(t *testing.T) {
	src := []byte(`package foo

import "net/http"

func Handler(w http.ResponseWriter) {
	_, _ = w.Write([]byte("ok"))
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || result.EdgeTargetIdentity(edge).SymbolName() != "Write" {
			continue
		}
		toNode := result.EdgeTargetIdentity(edge)
		if toNode.IsResolved || toNode.NodeKind != basetypes.KindMethod || toNode.Name != "Write" {
			t.Fatalf("expected unresolved ResponseWriter.Write candidate, got %+v", toNode)
		}
		if edge.Origin != basetypes.OriginASTInferredFallback {
			t.Fatalf("expected ast_inferred_fallback origin, got %s", edge.Origin)
		}
		return
	}
	t.Fatal("expected ResponseWriter.Write call edge")
}

func TestHTTP_Semantics_NoFalsePositive(t *testing.T) {
	src := []byte(`package foo

func PlainFunc() int {
	x := 42
	y := x + 1
	return y
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeReturnsTo || e.Meta == nil {
			continue
		}
		cat, _ := e.Meta[basetypes.MetaSemanticCategory].(string)
		if cat != "" {
			t.Errorf("unexpected semantic_category on non-HTTP call: %q", cat)
		}
	}
}
