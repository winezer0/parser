package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSHTTPArgumentSemanticsPreserveCallSites checks request, response and client flow labels.
func TestTSHTTPArgumentSemanticsPreserveCallSites(t *testing.T) {
	src := []byte(`function serve(req: any, res: any, value: string) {
  res.json(value);
  res.status(value);
  axios.post(value);
  fetch(value);
  consume(req.query(value));
}`)
	for _, tc := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(tc.opts).Extract("http-semantics.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]string{2: tsSemanticResponseEncode, 3: tsSemanticStatusWrite, 4: tsSemanticHTTPClient, 5: tsSemanticHTTPClient, 6: tsSemanticQueryGet}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf {
					continue
				}
				category, _ := edge.Meta[basetypes.MetaSemanticCategory].(string)
				if category == want[edge.Line] {
					delete(want, edge.Line)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing semantic argument facts: %v", want)
			}
		})
	}
}
