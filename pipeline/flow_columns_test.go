package pipeline_test

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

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

// TestNativeFlowColumns checks actual assignment and return anchors in both materialization modes.
func TestNativeFlowColumns(t *testing.T) {
	for _, test := range []struct {
		file, source string
		newPipe      func() *pipeline.ExtractPipeline
		want         []string
	}{
		{"main.c", "int f(int input) { int value = input; return value; }", c_lang.NewCExtractor, []string{"return:1:46", "value_flow:1:24"}},
		{"main.cpp", "int f(int input) { int value = input; return value; }", cpp.NewCppExtractor, []string{"return:1:46", "value_flow:1:24"}},
		{"Main.cs", "class C { int F(int input) { int value = input; return value; } }", csharp.NewCSharpExtractor, []string{"return:1:56", "value_flow:1:34"}},
		{"main.go", "package p\nfunc f(input string) string { value := input; return value }", golang.NewGoExtractor, []string{"return:2:54", "value_flow:2:31"}},
		{"Main.java", "class C { int f(int input) { int value = input; return value; } }", java.NewJavaExtractor, []string{"return:1:56", "value_flow:1:34"}},
		{"main.js", "function f(input) { let value = input; return value; }", javascript.NewJavaScriptExtractor, []string{"return:1:47", "value_flow:1:25"}},
		{"Main.kt", "fun f(input: String): String { val value = input; return value }", kotlin.NewKotlinExtractor, []string{"return:1:58", "value_flow:1:36"}},
		{"main.php", "<?php function f($input) { $value = $input; return $value; }", php.NewPHPExtractor, []string{"return:1:52", "value_flow:1:28"}},
		{"main.py", "def f(input):\n    value = input\n    return value\n", python.NewPythonExtractor, []string{"return:3:12", "value_flow:2:5"}},
		{"main.rs", "fn f(input: i32) -> i32 { let value = input; return value; }", rust.NewRustExtractor, []string{"return:1:53", "value_flow:1:31"}},
		{"main.ts", "function f(input: string): string { let value = input; return value; }", typescript.NewTypeScriptExtractor, []string{"return:1:63", "value_flow:1:41"}},
		{"unicode.js", "function f(input) { /*中*/ let value = input; return value; }", javascript.NewJavaScriptExtractor, []string{"return:1:55", "value_flow:1:33"}},
		{"multiline.java", "class C { int f(int input) { int\n    value = input;\n    return\n        value; } }", java.NewJavaExtractor, []string{"return:4:9", "value_flow:2:5"}},
	} {
		t.Run(test.file, func(t *testing.T) {
			for _, full := range []bool{false, true} {
				t.Run(fmt.Sprint(full), func(t *testing.T) {
					options := pipeline.DefaultExtractOptions()
					if full {
						options = pipeline.FullValueFlowOptions()
					}
					result, err := pipeline.ApplyExtractOptions(test.newPipe(), options).Extract(test.file, []byte(test.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					if result.Tree != nil {
						defer result.Tree.Close()
					}
					nodes := make(map[string]*basetypes.Node)
					for _, node := range result.Nodes {
						nodes[node.ID] = node
					}
					var got []string
					for _, edge := range result.Edges {
						if edge.Kind != basetypes.EdgeValueFlow && edge.Kind != basetypes.EdgeReturnsTo {
							continue
						}
						from, to := nodes[edge.From], nodes[edge.To]
						if from == nil || to == nil {
							continue
						}
						if edge.Kind == basetypes.EdgeValueFlow && from.Name == "input" && to.Name == "value" {
							got = append(got, fmt.Sprintf("value_flow:%d:%d", edge.Line, edge.SourceCol))
						}
						if from.Name == "value" && (to.Name == "f" || to.Name == "F") {
							got = append(got, fmt.Sprintf("return:%d:%d", edge.Line, edge.SourceCol))
						}
					}
					sort.Strings(got)
					if !reflect.DeepEqual(test.want, got) {
						t.Fatalf("flow anchors = %v, want %v", got, test.want)
					}
				})
			}
		})
	}
}
