package pipeline_test

import (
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
	"github.com/winezer0/parser/pipeline"
)

// TestNativeAsyncExecutionFacts exercises actual extractors without enabling value-flow stages.
func TestNativeAsyncExecutionFacts(t *testing.T) {
	for _, test := range []struct {
		name, file, source, mode string
		extractor                basetypes.Extractor
		awaited                  bool
	}{
		{"python", "native.py", "async def selected():\n    pass\nasync def run():\n    await selected()\n    selected()\n", basetypes.CallableAsyncDeferred, python.NewPythonExtractor(), true},
		{"javascript", "native.js", "async function selected() {} async function run() { await selected(); selected(); }", basetypes.CallableAsyncEager, javascript.NewJavaScriptExtractor(), true},
		{"javascript-generator", "generator.js", "async function* selected() { yield 1; } function run() { selected(); selected(); }", basetypes.CallableAsyncDeferred, javascript.NewJavaScriptExtractor(), false},
		{"typescript", "native.ts", "async function selected() {} async function run() { await selected(); selected(); }", basetypes.CallableAsyncEager, typescript.NewTypeScriptExtractor(), true},
		{"typescript-generator", "generator.ts", "async function* selected() { yield 1; } function run() { selected(); selected(); }", basetypes.CallableAsyncDeferred, typescript.NewTypeScriptExtractor(), false},
		{"rust", "native.rs", "async fn selected() {} async fn run() { selected().await; selected(); }", basetypes.CallableAsyncDeferred, rust.NewRustExtractor(), true},
		{"csharp", "native.cs", "class Demo { async System.Threading.Tasks.Task selected() {} async System.Threading.Tasks.Task run() { await selected(); selected(); } }", basetypes.CallableAsyncEager, csharp.NewCSharpExtractor(), true},
		{"cpp", "native.cpp", "Task selected() {} Task run() { co_await selected(); selected(); }", "", cpp.NewCppExtractor(), true},
		{"kotlin", "native.kt", "suspend fun selected() {}\nsuspend fun run() { selected(); selected() }", "", kotlin.NewKotlinExtractor(), false},
		{"java", "Demo.java", "class Demo { void selected() {} void run() { selected(); selected(); } }", "", java.NewJavaExtractor(), false},
		{"go", "native.go", "package demo\nfunc selected() {}\nfunc run() { selected(); selected() }", "", golang.NewGoExtractor(), false},
		{"c", "native.c", "void selected() {} void run() { selected(); selected(); }", "", c_lang.NewCExtractor(), false},
		{"php", "native.php", "<?php function selected() {} function run() { selected(); selected(); }", "", php.NewPHPExtractor(), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extractor.Extract(test.file, []byte(test.source), nil)
			require.NoError(t, err)
			if tree, ok := result.Tree.(*pipeline.ParseTree); ok {
				defer tree.Close()
			}
			modes := make(map[string]any)
			for _, node := range result.Nodes {
				if node.Name == "selected" && basetypes.IsCallableNodeKind(node.Kind) {
					modes[node.Name] = node.Meta[basetypes.MetaCallableExecution]
				}
			}
			require.Contains(t, modes, "selected")
			if test.mode == "" {
				require.Nil(t, modes["selected"])
			} else {
				require.Equal(t, test.mode, modes["selected"])
			}
			positions := make(map[string]bool)
			awaited := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || result.EdgeTargetIdentity(edge).Name != "selected" {
					continue
				}
				id, _ := edge.Meta[basetypes.MetaOccurrenceID].(string)
				require.NotEmpty(t, id)
				value := edge.Meta[basetypes.MetaCallResultAwaited] == true
				positions[id] = value
			}
			require.Len(t, positions, 2)
			for _, value := range positions {
				if value {
					awaited++
				}
			}
			if test.awaited {
				require.Equal(t, 1, awaited)
			} else {
				require.Zero(t, awaited)
			}
		})
	}
}

// TestNativeAsyncClosureOwnership keeps registration and object creation separate from execution.
func TestNativeAsyncClosureOwnership(t *testing.T) {
	for _, test := range []struct {
		name, file, source string
		extractor          basetypes.Extractor
	}{
		{"javascript", "closure.js", "function run() { register(async () => { selected(); }); }", javascript.NewJavaScriptExtractor()},
		{"typescript", "closure.ts", "function run() { register(async () => { selected(); }); }", typescript.NewTypeScriptExtractor()},
		{"csharp", "closure.cs", "class C { void Run() { Register(async () => { Selected(); }); } }", csharp.NewCSharpExtractor()},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extractor.Extract(test.file, []byte(test.source), nil)
			require.NoError(t, err)
			if tree, ok := result.Tree.(*pipeline.ParseTree); ok {
				defer tree.Close()
			}
			closures := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					require.Equal(t, basetypes.CallableAsyncEager, node.Meta[basetypes.MetaCallableExecution], "node=%+v diagnostics=%+v", node, result.Quality.Diagnostics)
					closures[node.ID] = true
				}
			}
			require.Len(t, closures, 1)
			found := false
			for _, edge := range result.Edges {
				require.NotEqual(t, basetypes.EdgeSpawns, edge.Kind)
				name := result.EdgeTargetIdentity(edge).Name
				if edge.Kind == basetypes.EdgeCalls && (name == "selected" || name == "Selected") {
					require.True(t, closures[edge.From])
					found = true
				}
			}
			require.True(t, found)
		})
	}
}
