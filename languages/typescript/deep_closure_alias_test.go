package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSDeepClosureAliasCallTracksCapturedWrite checks aliases across nested blocks.
func TestTSDeepClosureAliasCallTracksCapturedWrite(t *testing.T) {
	cases := []struct {
		name    string
		binding string
		vary    bool
	}{
		{"called", "const alias = change; { const next = alias; next(); }", true},
		{"reassigned", "let alias = change; alias = () => {}; { const next = alias; next(); }", false},
		{"shadowed", "const alias = change; { const alias = () => {}; const next = alias; next(); }", false},
		{"catch", "const alias = change; try { throw () => {}; } catch (alias) { alias(); }", false},
		{"for_of", "const alias = change; for (const alias of [() => {}]) { alias(); }", false},
	}
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, tc := range cases {
		for _, mode := range []struct {
			name string
			opts pipeline.ExtractOptions
		}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
			t.Run(tc.name+"/"+mode.name, func(t *testing.T) {
				src := []byte("class Alpha { run(): void {} }\nclass Beta { run(): void {} }\nfunction use() {\n  let item: Alpha = new Alpha();\n  const change = () => { item = new Beta() as any; };\n  { " + tc.binding + " }\n  item.run();\n}")
				result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("deep-alias.ts", src, nil)
				if err != nil {
					t.Fatal(err)
				}
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeCalls || edge.Line != 7 || edge.Meta[basetypes.MetaReceiver] != "item" {
						continue
					}
					if tc.vary {
						if edge.Meta[basetypes.MetaReceiverType] != nil || edge.Meta[basetypes.MetaReceiverMayVary] != true {
							t.Fatalf("deep alias kept stale receiver: %v", edge.Meta)
						}
					} else if edge.Meta[basetypes.MetaReceiverType] != "Alpha" || edge.Meta[basetypes.MetaReceiverMayVary] == true {
						t.Fatalf("unrelated alias changed receiver: %v", edge.Meta)
					}
					return
				}
				t.Fatal("missing receiver call")
			})
		}
	}
}
