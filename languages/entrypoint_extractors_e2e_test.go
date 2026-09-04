package languages_test

import (
	"io"
	"testing"

	"github.com/winezer0/parser/basetypes"
	clanguage "github.com/winezer0/parser/languages/c_lang"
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
)

func TestLocalExtractorsProduceEntrypointRelevantFacts(t *testing.T) {
	tests := []struct {
		name       string
		file       string
		source     string
		extractor  func() basetypes.Extractor
		entryName  string
		entryKind  basetypes.NodeKind
		wantArity  int
		wantStatic bool
	}{
		{"c", "main.c", "int main(void) { return 0; }", func() basetypes.Extractor { return clanguage.NewCExtractor() }, "main", basetypes.KindFunction, 0, false},
		{"cpp", "main.cpp", "int main(int argc, char **argv) { return argc; }", func() basetypes.Extractor { return cpp.NewCppExtractor() }, "main", basetypes.KindFunction, 2, false},
		{"csharp", "Program.cs", "public class Program { public static void Main(string[] args) {} }", func() basetypes.Extractor { return csharp.NewCSharpExtractor() }, "Main", basetypes.KindMethod, 1, true},
		{"go", "main.go", "package main\nfunc main() {}", func() basetypes.Extractor { return golang.NewGoExtractor() }, "main", basetypes.KindFunction, 0, false},
		{"java", "App.java", "class App { public static void main(String[] args) {} }", func() basetypes.Extractor { return java.NewJavaExtractor() }, "main", basetypes.KindMethod, 1, true},
		{"kotlin", "Main.kt", "fun main(args: Array<String>) {}", func() basetypes.Extractor { return kotlin.NewKotlinExtractor() }, "main", basetypes.KindFunction, 1, false},
		{"rust", "main.rs", "fn main() {}", func() basetypes.Extractor { return rust.NewRustExtractor() }, "main", basetypes.KindFunction, 0, false},
		{"javascript", "main.js", "function main() {}", func() basetypes.Extractor { return javascript.NewJavaScriptExtractor() }, "main", basetypes.KindFunction, 0, false},
		{"typescript", "main.ts", "function main() {}", func() basetypes.Extractor { return typescript.NewTypeScriptExtractor() }, "main", basetypes.KindFunction, 0, false},
		{"php", "main.php", "<?php function main() {}", func() basetypes.Extractor { return php.NewPHPExtractor() }, "main", basetypes.KindFunction, 0, false},
		{"python", "main.py", "def main():\n    pass\n", func() basetypes.Extractor { return python.NewPythonExtractor() }, "main", basetypes.KindFunction, 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			extractor := tc.extractor()
			if closer, ok := extractor.(io.Closer); ok {
				t.Cleanup(func() { _ = closer.Close() })
			}
			result, err := extractor.Extract(tc.file, []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found *basetypes.Node
			for _, node := range result.Nodes {
				if node != nil && node.Name == tc.entryName && node.Kind == tc.entryKind {
					found = node
					break
				}
			}
			if found == nil {
				t.Fatalf("entrypoint declaration %q not extracted from %s", tc.entryName, tc.file)
			}
			if found.ArgCount == nil || !found.ArgCount.Contains(tc.wantArity) || found.ArgCount.Min != tc.wantArity || found.ArgCount.Max == nil || *found.ArgCount.Max != tc.wantArity {
				t.Fatalf("%s arity = %#v, want %d", tc.name, found.ArgCount, tc.wantArity)
			}
			if tc.wantStatic && found.Meta[basetypes.MetaIsStatic] != true {
				t.Fatalf("%s static metadata = %#v, want true", tc.name, found.Meta)
			}
		})
	}
}
