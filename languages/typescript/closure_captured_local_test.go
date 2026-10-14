package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSCapturedLocalFieldKeepsClosureOwner checks typed local captures.
func TestTSCapturedLocalFieldKeepsClosureOwner(t *testing.T) {
	src := []byte("class Box { value = 0; }\nfunction outer(){ const b: Box = new Box(); const inner=()=>{b.value=1}; }")
	for _, opts := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewTypeScriptExtractorWithOptions(opts).Extract("capture.ts", src, nil)
		if err != nil {
			t.Fatal(err)
		}
		fieldID := tsFindFieldNodeID(result, "Box", "value")
		var closureID string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindClosure {
				closureID = node.ID
			}
		}
		found := false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeWrites && edge.To == fieldID && edge.From == closureID {
				found = true
			}
		}
		if fieldID == "" || closureID == "" || !found {
			t.Fatalf("capture field=%q closure=%q found=%v", fieldID, closureID, found)
		}
	}
}

// TestTSCapturedLocalRespectsShadowAndDeclarationOrder avoids borrowing Box evidence.
func TestTSCapturedLocalRespectsShadowAndDeclarationOrder(t *testing.T) {
	for _, source := range []string{
		"class Box { value = 0; }\nfunction outer(){ const b: Box = new Box(); { const b = {value: 0}; const inner=()=>{b.value=1}; } }",
		"class Box { value = 0; }\nfunction outer(){ const inner=()=>{b.value=1}; const b: Box = new Box(); }",
	} {
		result, err := NewTypeScriptExtractor().Extract("shadow.ts", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		fieldID := tsFindFieldNodeID(result, "Box", "value")
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeWrites && edge.To == fieldID {
				t.Fatalf("borrowed Box field for shadowed or future binding: %s", source)
			}
		}
	}
}
