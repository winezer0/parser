package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustResponseEncodeRequiresFrameworkEvidence checks call categories.
func TestRustResponseEncodeRequiresFrameworkEvidence(t *testing.T) {
	const source = `fn run(body: i32) {
    object.json(body);
    json(body);
    HttpResponse::Ok().json(body);
    actix_web::HttpResponse::Ok().json(body);
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewRustExtractorWithOptions(options).Extract("response.rs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line < 2 || edge.Line > 5 {
			continue
		}
		category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
		if edge.Line == 5 && category == rustSemanticResponseEncode {
			seen[5] = true
		}
		if edge.Line < 5 && category == rustSemanticResponseEncode {
			t.Errorf("line %d false response category: %+v", edge.Line, edge)
		}
	}
	if !seen[5] {
		t.Fatal("missing Actix response category")
	}
}
