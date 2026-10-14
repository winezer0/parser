package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJSRequestHelpersClassifyArgumentFacts keeps request sources distinct.
func TestJSRequestHelpersClassifyArgumentFacts(t *testing.T) {
	source := []byte("function run(req, key) {\n" +
		"  req.query.get(key);\n" +
		"  req.params.get(key);\n" +
		"  req.headers.get(key);\n" +
		"  req.cookies.get(key);\n" +
		"  req.body.read(key);\n" +
		"  req.other.get(key);\n" +
		"}\n")
	want := map[int]string{2: jsSemanticQueryGet, 3: jsSemanticPathValue, 4: jsSemanticHeaderValue,
		5: jsSemanticCookieValue, 6: jsSemanticBodyValue, 7: jsSemanticRequestBinding}
	for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
		result, err := NewJavaScriptExtractorWithOptions(options).Extract("request.js", source, nil)
		if err != nil {
			t.Fatal(err)
		}
		var keyID string
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindParam && node.Name == "key" {
				keyID = node.ID
			}
		}
		if keyID == "" {
			t.Fatal("missing key parameter")
		}
		seen := map[int]int{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeArgOf || edge.From != keyID || edge.Line < 2 || edge.Line > 7 {
				continue
			}
			seen[edge.Line]++
			if edge.Meta[basetypes.MetaSemanticCategory] != want[edge.Line] {
				t.Errorf("line %d request category = %#v, want %q", edge.Line, edge.Meta[basetypes.MetaSemanticCategory], want[edge.Line])
			}
		}
		for line := range want {
			if seen[line] != 1 {
				t.Errorf("line %d argument facts = %d, want 1", line, seen[line])
			}
		}
	}
}
