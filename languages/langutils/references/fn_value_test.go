package references

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestEmitFnValueCandidates_UsesASTInferredOrigin Verifies that function value reference candidates use a structured AST origin.
func TestEmitFnValueCandidates_UsesASTInferredOrigin(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	cands := []FnValueCandidate{{
		FromID:   "caller",
		Name:     "handler",
		FilePath: "router.go",
		Line:     8,
	}}

	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "router.go", FileID: "router.go", Language: basetypes.LanguageGo, Result: result})
	EmitFnValueCandidates(em, cands)

	if len(result.Edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(result.Edges))
	}
	edge := result.Edges[0]
	if edge.Kind != basetypes.EdgeReferences {
		t.Fatalf("expected references edge, got %s", edge.Kind)
	}
	if edge.Origin != basetypes.OriginASTInferred {
		t.Fatalf("expected ast_inferred origin, got %s", edge.Origin)
	}
	if len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaCallbackCandidate {
		t.Fatalf("expected callback candidate via, got %v", edge.Vias)
	}
	if edge.Meta[basetypes.MetaFnValueName] != "handler" {
		t.Fatalf("expected fn value meta, got %v", edge.Meta[basetypes.MetaFnValueName])
	}
	if edge.Meta[basetypes.MetaRefContext] != basetypes.RefContextCallback {
		t.Fatalf("expected callback reference context, got %v", edge.Meta[basetypes.MetaRefContext])
	}
}
