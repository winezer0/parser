package pipeline_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/pipeline"
)

// TestNativeConditionalReferenceRead retains a source-anchored read after branch rebinding.
func TestNativeConditionalReferenceRead(t *testing.T) {
	for _, tc := range []struct {
		language, file string
		newPipe        func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{{"java", "ConditionalFlow.java", java.NewJavaExtractorWithOptions}, {"csharp", "ConditionalFlow.cs", csharp.NewCSharpExtractorWithOptions}} {
		t.Run(tc.language, func(t *testing.T) {
			path := filepath.Join("..", "..", "vulndemo", "others", "full-value-flow", tc.language, tc.file)
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			result, err := tc.newPipe(pipeline.FullValueFlowOptions()).Extract(path, source, nil)
			if err != nil {
				t.Fatal(err)
			}
			line, col := 0, 0
			for index, text := range strings.Split(string(source), "\n") {
				if strings.Contains(text, "reference_keepOut = first.value") {
					line, col = index+1, strings.LastIndex(text, "first.value")+1
				}
			}
			for _, node := range result.Nodes {
				if node.StartLine == line && node.StartCol == col && node.Meta[basetypes.MetaValueAccess] == basetypes.ValueAccessRead {
					if node.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate || len(basetypes.ValuePossibleObjects(node.Meta)) < 2 {
						t.Fatalf("conditional read lost candidate aliases: %+v", node.Meta)
					}
					return
				}
			}
			t.Fatalf("missing native read at %d:%d", line, col)
		})
	}
}
