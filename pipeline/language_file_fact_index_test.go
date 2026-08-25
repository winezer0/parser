package pipeline_test

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/direct/mybatis"
	"github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	goextractor "github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
)

// TestAllExtractorEntrypointsPublishFileFactIndex verifies the common file
// fact contract for every registered language extractor.
func TestAllExtractorEntrypointsPublishFileFactIndex(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		source  string
		extract func(string, []byte) (*basetypes.ExtractionResult, error)
	}{
		{name: "C", file: "sample.c", source: "int add(int a, int b) { return a + b; }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return c_lang.NewCExtractor().Extract(file, source, nil)
		}},
		{name: "C++", file: "sample.cpp", source: "class Box { int value; }; int add(int a, int b) { return a + b; }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return cpp.NewCppExtractor().Extract(file, source, nil)
		}},
		{name: "CSharp", file: "sample.cs", source: "class Demo { int Add(int a, int b) { return a + b; } }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return csharp.NewCSharpExtractor().Extract(file, source, nil)
		}},
		{name: "Go", file: "sample.go", source: "package sample\nfunc Add(a, b int) int { return a + b }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return goextractor.NewGoExtractor().Extract(file, source, nil)
		}},
		{name: "Java", file: "Demo.java", source: "class Demo { int add(int a, int b) { return a + b; } }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return java.NewJavaExtractor().Extract(file, source, nil)
		}},
		{name: "JavaScript", file: "sample.js", source: "function add(a, b) { return a + b; }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return javascript.NewJavaScriptExtractor().Extract(file, source, nil)
		}},
		{name: "Kotlin", file: "Sample.kt", source: "fun add(a: Int, b: Int): Int { return a + b }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return kotlin.NewKotlinExtractor().Extract(file, source, nil)
		}},
		{name: "PHP", file: "sample.php", source: "<?php function add($a, $b) { return $a + $b; }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return php.NewPHPExtractor().Extract(file, source, nil)
		}},
		{name: "Python", file: "sample.py", source: "def add(a, b):\n    return a + b\n", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return python.NewPythonExtractor().Extract(file, source, nil)
		}},
		{name: "Rust", file: "sample.rs", source: "fn add(a: i32, b: i32) -> i32 { a + b }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return rust.NewRustExtractor().Extract(file, source, nil)
		}},
		{name: "TypeScript", file: "sample.ts", source: "function add(a: number, b: number): number { return a + b; }", extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return typescript.NewTypeScriptExtractor().Extract(file, source, nil)
		}},
		{name: "MyBatis", file: "Mapper.xml", source: `<mapper namespace="demo.Mapper"><select id="find">SELECT 1</select></mapper>`, extract: func(file string, source []byte) (*basetypes.ExtractionResult, error) {
			return mybatis.NewMyBatisExtractor().Extract(file, source, nil)
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extract(test.file, []byte(test.source))
			if err != nil {
				t.Fatalf("extract failed: %v", err)
			}
			if result == nil || result.FileFactIndex == nil {
				t.Fatal("extractor did not publish FileFactIndex")
			}
			if test.name != "MyBatis" && (result.FileFactIndex.SyntaxFacts() == nil || len(result.FileFactIndex.SyntaxFacts().All()) == 0) {
				t.Fatal("extractor did not publish syntax facts")
			}
			if len(result.FileFactIndex.Functions()) == 0 {
				t.Fatal("extractor did not publish function facts")
			}

			scenarios := []struct {
				name       string
				source     string
				allowError bool
			}{
				{name: "empty", source: ""},
				{name: "malformed", source: "%%% malformed source !!!", allowError: true},
				{name: "large", source: strings.Repeat(test.source+"\n", 100)},
			}
			for _, scenario := range scenarios {
				t.Run(scenario.name, func(t *testing.T) {
					result, err := test.extract(test.file, []byte(scenario.source))
					if err != nil {
						if scenario.allowError {
							return
						}
						t.Fatalf("extract failed: %v", err)
					}
					if result == nil || result.FileFactIndex == nil {
						t.Fatal("extractor did not publish FileFactIndex")
					}
				})
			}
		})
	}
}
