package pipeline_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/pipeline"
)

// TestNativeAwaitCallBindings preserves exact result sites with and without base facts.
func TestNativeAwaitCallBindings(t *testing.T) {
	for _, tc := range []struct {
		language, extension string
		newPipe             func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{"javascript", "js", javascript.NewJavaScriptExtractorWithOptions},
		{"typescript", "ts", typescript.NewTypeScriptExtractorWithOptions},
		{"python", "py", python.NewPythonExtractorWithOptions},
		{"csharp", "cs", csharp.NewCSharpExtractorWithOptions},
		{"rust", "rs", rust.NewRustExtractorWithOptions},
		{"kotlin", "kt", kotlin.NewKotlinExtractorWithOptions},
	} {
		t.Run(tc.language, func(t *testing.T) {
			path := filepath.Join("..", "..", "vulndemo", "others", "full-value-flow", tc.language, "async."+tc.extension)
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fullOnly := pipeline.FullValueFlowOptions()
			fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			var baseline string
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
			}{
				{"full", pipeline.FullValueFlowOptions()}, {"full-only", fullOnly},
			} {
				result, err := tc.newPipe(mode.options).Extract(path, source, nil)
				if err != nil {
					t.Fatal(err)
				}
				got := nativeAwaitBindingSnapshot(t, result)
				if mode.name == "full" {
					baseline = got
				} else if got != baseline {
					t.Errorf("stage-dependent await bindings: full=%s full-only=%s", baseline, got)
				}
			}
		})
	}
}

// nativeAwaitBindingSnapshot checks exact call results and rejects generic callee shortcuts.
func nativeAwaitBindingSnapshot(t *testing.T, result *basetypes.ExtractionResult) string {
	t.Helper()
	wanted := map[string]string{"async_middle": "async_identity", "async_awaitOut": "async_identity", "async_wrapperOut": "async_middle", "async_isolationOut": "async_identity"}
	seen := map[string]bool{}
	var snapshot []string
	for _, edge := range result.Edges {
		target := basetypes.ToNodeFromID(edge.To).Name
		callee, ok := wanted[target]
		if !ok {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		if from.Name != callee {
			continue
		}
		if edge.Kind != basetypes.EdgeReturnsTo || edge.Meta[basetypes.MetaReturnsToCall] != true || edge.SourceCol <= 0 || edge.SourceFile == "" {
			t.Errorf("call result lacks exact binding: %+v", edge)
		}
		seen[target] = true
		snapshot = append(snapshot, fmt.Sprintf("%s:%s:%d:%d", from.Name, target, edge.Line, edge.SourceCol))
	}
	for target := range wanted {
		if !seen[target] {
			t.Errorf("missing native await result: %s", target)
		}
	}
	slices.Sort(snapshot)
	return strings.Join(snapshot, "|")
}
