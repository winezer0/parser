package pipeline_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/pipeline"
)

// TestNativeCapturedMutableReturn requires mutable lexical storage to reach its deferred return.
func TestNativeCapturedMutableReturn(t *testing.T) {
	for _, test := range []struct {
		language, file string
		newPipe        func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{"go", "capture_timing.go", golang.NewGoExtractorWithOptions},
		{"javascript", "capture_timing.js", javascript.NewJavaScriptExtractorWithOptions},
		{"python", "capture_timing.py", python.NewPythonExtractorWithOptions},
	} {
		t.Run(test.language, func(t *testing.T) {
			path := filepath.Join("..", "..", "vulndemo", "others", "full-value-flow", test.language, test.file)
			source, err := os.ReadFile(path)
			require.NoError(t, err)
			result, err := test.newPipe(pipeline.FullValueFlowOptions()).Extract(path, source, nil)
			require.NoError(t, err)
			defer result.Tree.Release()
			owners := make(map[string]bool)
			for _, node := range result.Nodes {
				if node.Name == "captured_mutation_factory" {
					owners[node.ID] = true
				}
			}
			storage := make(map[string]bool)
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeMemberOf && owners[edge.To] {
					storage[edge.From] = true
				}
			}
			captured := make(map[string]bool)
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.Meta[basetypes.MetaValueAssumption] == basetypes.ValueAssumptionDeferredCapture {
					captured[edge.From] = true
				}
			}
			var definitions []string
			for _, node := range result.Nodes {
				if node.Name == "current" && node.Kind == basetypes.KindLocal && captured[node.ID] && storage[node.ID] {
					definitions = append(definitions, node.Name)
				}
			}
			if test.language == "go" || test.language == "python" || test.language == "javascript" {
				require.Equal(t, []string{"current", "current"}, definitions)
			} else {
				require.Equal(t, []string{"current"}, definitions)
			}
		})
	}
}

// TestNativeReturnedCallableIdentity requires executable identity without leaking body parameters.
func TestNativeReturnedCallableIdentity(t *testing.T) {
	for _, test := range []struct {
		language, file string
		newPipe        func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
		kind           basetypes.NodeKind
	}{
		{"c", "returned_callback.c", c_lang.NewCExtractorWithOptions, basetypes.KindFunction},
		{"cpp", "returned_callback.cpp", cpp.NewCppExtractorWithOptions, basetypes.KindClosure},
		{"csharp", "ReturnedCallback.cs", csharp.NewCSharpExtractorWithOptions, basetypes.KindClosure},
		{"go", "returned_callback.go", golang.NewGoExtractorWithOptions, basetypes.KindClosure},
		{"java", "ReturnedCallback.java", java.NewJavaExtractorWithOptions, basetypes.KindClosure},
		{"javascript", "returned_callback.js", javascript.NewJavaScriptExtractorWithOptions, basetypes.KindClosure},
		{"kotlin", "returned_callback.kt", kotlin.NewKotlinExtractorWithOptions, basetypes.KindClosure},
		{"php", "returned_callback.php", php.NewPHPExtractorWithOptions, basetypes.KindClosure},
		{"python", "returned_callback.py", python.NewPythonExtractorWithOptions, basetypes.KindFunction},
		{"rust", "returned_callback.rs", rust.NewRustExtractorWithOptions, basetypes.KindClosure},
		{"typescript", "returned_callback.ts", typescript.NewTypeScriptExtractorWithOptions, basetypes.KindClosure},
	} {
		t.Run(test.language, func(t *testing.T) {
			path := filepath.Join("..", "..", "vulndemo", "others", "full-value-flow", test.language, test.file)
			source, err := os.ReadFile(path)
			require.NoError(t, err)
			fullOnly := pipeline.FullValueFlowOptions()
			fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			for _, options := range []pipeline.ExtractOptions{pipeline.FullValueFlowOptions(), fullOnly, pipeline.DefaultExtractOptions()} {
				result, err := test.newPipe(options).Extract(path, source, nil)
				require.NoError(t, err)
				assertReturnedIdentity(t, result, test.kind)
				if result.Tree != nil {
					result.Tree.Release()
				}
			}
		})
	}
}

// TestNativeCapturedReturnIdentity requires actual captured-value use in the returned body.
func TestNativeCapturedReturnIdentity(t *testing.T) {
	for _, test := range []struct {
		language, file string
		newPipe        func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{"javascript", "captured_callback.js", javascript.NewJavaScriptExtractorWithOptions},
		{"python", "captured_callback.py", python.NewPythonExtractorWithOptions},
		{"kotlin", "captured_callback.kt", kotlin.NewKotlinExtractorWithOptions},
		{"cpp", "captured_callback.cpp", cpp.NewCppExtractorWithOptions},
	} {
		t.Run(test.language, func(t *testing.T) {
			path := filepath.Join("..", "..", "vulndemo", "others", "full-value-flow", test.language, test.file)
			source, err := os.ReadFile(path)
			require.NoError(t, err)
			pipe := test.newPipe(pipeline.FullValueFlowOptions())
			result, err := pipe.Extract(path, source, nil)
			require.NoError(t, err)
			if result.Tree != nil {
				defer result.Tree.Release()
			}
			var factory, parameter, executable string
			for _, node := range result.Nodes {
				if node.Name == "captured_factory" {
					factory = node.ID
				}
				if node.Name == "value" && node.Kind == basetypes.KindParam {
					parameter = node.ID
				}
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeValueFlow && edge.To == factory && (basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindClosure || basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindFunction) {
					executable = edge.From
				}
			}
			require.NotEmpty(t, parameter)
			require.NotEmpty(t, executable)
			found := false
			for _, edge := range result.Edges {
				found = found || edge.Kind == basetypes.EdgeValueFlow && edge.From == parameter && edge.To == executable
			}
			operations, err := pipe.SourceOperationSpans(path, source)
			require.NoError(t, err)
			index, err := lexical.New(result.LexicalSnapshot)
			require.NoError(t, err)
			var lookups []basetypes.LexicalLookup
			for _, operation := range operations {
				for _, value := range operation.Returns {
					if value.Text == "value" {
						lookups = append(lookups, index.Lookup(value.Text, basetypes.LexicalPosition{Line: value.StartLine, Column: value.StartCol}))
					}
				}
			}
			require.True(t, found, "captured return missing; lookups=%+v", lookups)
		})
	}
}

// assertReturnedIdentity rejects scalar body sources and competing executable declarations.
func assertReturnedIdentity(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind) {
	t.Helper()
	var factory string
	for _, node := range result.Nodes {
		if node.Name == "returned_identity" {
			factory = node.ID
		}
	}
	require.NotEmpty(t, factory)
	var actual []basetypes.NodeKind
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && edge.To == factory {
			actual = append(actual, basetypes.ToNodeFromID(edge.From).NodeKind)
		}
	}
	require.Equal(t, []basetypes.NodeKind{kind}, actual)
}
