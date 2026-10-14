package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaExternalReturnFieldWritesKeepEvidence checks assignment and update sites.
func TestJavaExternalReturnFieldWritesKeepEvidence(t *testing.T) {
	const source = `class Use {
 void write(Supplier supplier) { supplier.makeHolder().box.x = 1; supplier.makeHolder().box.x++; }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", func() pipeline.ExtractOptions {
			o := pipeline.FullValueFlowOptions()
			o.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return o
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("return-writes.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			writes, reads := 0, 0
			for _, edge := range result.Edges {
				if edge.Line != 2 || basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				if edge.Kind != basetypes.EdgeWrites && edge.Kind != basetypes.EdgeReads {
					continue
				}
				if basetypes.IsResolvedTarget(edge.To) || edge.Meta[basetypes.MetaReceiverCallSite] == "" || edge.Meta[basetypes.MetaReceiverFieldPath] != "box" {
					t.Errorf("field receiver evidence=%#v", edge)
				}
				if edge.Kind == basetypes.EdgeWrites {
					writes++
				} else {
					reads++
				}
			}
			if writes != 2 || reads != 1 {
				t.Errorf("writes=%d reads=%d", writes, reads)
			}
		})
	}
}
