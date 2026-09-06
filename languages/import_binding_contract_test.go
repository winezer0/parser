package languages_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	clang "github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	golanglang "github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
)

// TestImportBindingContractAcrossLanguages verifies every extractor emits the unified import identity fields.
func TestImportBindingContractAcrossLanguages(t *testing.T) {
	tests := []struct {
		name, file, source string
		extractor          basetypes.Extractor
	}{
		{name: "c", file: "main.c", source: `#include "pkg/api.h"`, extractor: clang.NewCExtractor()},
		{name: "cpp", file: "main.cpp", source: `#include "pkg/api.hpp"`, extractor: cpp.NewCppExtractor()},
		{name: "csharp", file: "Main.cs", source: `using Alpha.Service; class Main {}`, extractor: csharp.NewCSharpExtractor()},
		{name: "go", file: "main.go", source: "package main\nimport \"example.com/lib\"", extractor: golanglang.NewGoExtractor()},
		{name: "java", file: "Main.java", source: `import alpha.Service; class Main {}`, extractor: java.NewJavaExtractor()},
		{name: "javascript", file: "main.js", source: `import { run } from "./service";`, extractor: javascript.NewJavaScriptExtractor()},
		{name: "kotlin", file: "Main.kt", source: `import alpha.Service`, extractor: kotlin.NewKotlinExtractor()},
		{name: "php", file: "main.php", source: `<?php use Alpha\Service;`, extractor: php.NewPHPExtractor()},
		{name: "python", file: "main.py", source: `from alpha import service`, extractor: python.NewPythonExtractor()},
		{name: "rust", file: "main.rs", source: `use alpha::service;`, extractor: rust.NewRustExtractor()},
		{name: "typescript", file: "main.ts", source: `import { run } from "./service";`, extractor: typescript.NewTypeScriptExtractor()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extractor.Extract(test.file, []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.ImportBindingFacts) == 0 {
				t.Fatal("extractor emitted no import binding")
			}
			for _, fact := range result.ImportBindingFacts {
				if fact.RawImportPath == "" || fact.ImportPath == "" || !basetypes.IsCodeUnitKind(fact.UnitHint.UnitKind) || fact.UnitHint.LogicalPath == "" {
					t.Fatalf("incomplete import binding: %+v", fact)
				}
			}
		})
	}
}
