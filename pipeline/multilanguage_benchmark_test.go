package pipeline_test

import (
	"testing"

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

type languageBenchmarkFixture struct {
	filePath string
	source   []byte
	newPipe  func() *pipeline.ExtractPipeline
}

// BenchmarkMultilanguageExtraction measures repeated parser extraction across built-in languages.
func BenchmarkMultilanguageExtraction(b *testing.B) {
	fixtures := map[string]languageBenchmarkFixture{
		"c":          {"main.c", []byte("int main() { int value = 1; return value; }\n"), func() *pipeline.ExtractPipeline { return c_lang.NewCExtractor() }},
		"cpp":        {"main.cpp", []byte("int main() { int value = 1; return value; }\n"), func() *pipeline.ExtractPipeline { return cpp.NewCppExtractor() }},
		"csharp":     {"Program.cs", []byte("class Program { static int Main() { int value = 1; return value; } }\n"), func() *pipeline.ExtractPipeline { return csharp.NewCSharpExtractor() }},
		"go":         {"main.go", []byte("package main\nfunc main() { value := 1; _ = value }\n"), func() *pipeline.ExtractPipeline { return golang.NewGoExtractor() }},
		"java":       {"Main.java", []byte("class Main { int run() { int value = 1; return value; } }\n"), func() *pipeline.ExtractPipeline { return java.NewJavaExtractor() }},
		"javascript": {"main.js", []byte("function main() { const value = 1; return value; }\n"), func() *pipeline.ExtractPipeline { return javascript.NewJavaScriptExtractor() }},
		"kotlin":     {"Main.kt", []byte("fun main() { val value = 1; println(value) }\n"), func() *pipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() }},
		"php":        {"main.php", []byte("<?php function main() { $value = 1; return $value; }\n"), func() *pipeline.ExtractPipeline { return php.NewPHPExtractor() }},
		"python":     {"main.py", []byte("def main():\n    value = 1\n    return value\n"), func() *pipeline.ExtractPipeline { return python.NewPythonExtractor() }},
		"rust":       {"main.rs", []byte("fn main() { let value = 1; println!(\"{}\", value); }\n"), func() *pipeline.ExtractPipeline { return rust.NewRustExtractor() }},
		"typescript": {"main.ts", []byte("function main(): number { const value = 1; return value; }\n"), func() *pipeline.ExtractPipeline { return typescript.NewTypeScriptExtractor() }},
	}

	for name, fixture := range fixtures {
		fixture := fixture
		b.Run(name, func(b *testing.B) {
			extractor := fixture.newPipe()
			b.ReportAllocs()
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				result, err := extractor.Extract(fixture.filePath, fixture.source, nil)
				if err != nil {
					b.Fatal(err)
				}
				if result == nil || len(result.Nodes) == 0 {
					b.Fatal("extraction returned no nodes")
				}
			}
		})
	}
}
