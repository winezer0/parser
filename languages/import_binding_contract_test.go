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
				if fact.ImportSiteID == "" || fact.RawImportPath == "" || fact.ImportPath == "" || !basetypes.IsCodeUnitKind(fact.UnitHint.UnitKind) || fact.UnitHint.LogicalPath == "" {
					t.Fatalf("incomplete import binding: %+v", fact)
				}
			}
		})
	}
}

// TestSpecialImportBindingContract verifies syntax-only import forms do not depend on graph edges for persistence.
func TestSpecialImportBindingContract(t *testing.T) {
	tests := []struct {
		name, file, source, kind string
		extractor                basetypes.Extractor
	}{
		{name: "c include", file: "main.c", source: `#include "pkg/api.h"`, kind: basetypes.ImportBindingKindInclude, extractor: clang.NewCExtractor()},
		{name: "cpp include", file: "main.cpp", source: `#include "pkg/api.hpp"`, kind: basetypes.ImportBindingKindInclude, extractor: cpp.NewCppExtractor()},
		{name: "php include", file: "main.php", source: `<?php include "pkg/api.php";`, kind: basetypes.ImportBindingKindInclude, extractor: php.NewPHPExtractor()},
		{name: "go side effect", file: "main.go", source: "package main\nimport _ \"example.com/setup\"", kind: basetypes.ImportBindingKindSideEffect, extractor: golanglang.NewGoExtractor()},
		{name: "go wildcard", file: "main.go", source: "package main\nimport . \"example.com/api\"", kind: basetypes.ImportBindingKindWildcard, extractor: golanglang.NewGoExtractor()},
		{name: "java wildcard", file: "Main.java", source: "import alpha.*;\nclass Main {}", kind: basetypes.ImportBindingKindWildcard, extractor: java.NewJavaExtractor()},
		{name: "kotlin wildcard", file: "Main.kt", source: `import alpha.*`, kind: basetypes.ImportBindingKindWildcard, extractor: kotlin.NewKotlinExtractor()},
		{name: "rust wildcard", file: "main.rs", source: `use alpha::*;`, kind: basetypes.ImportBindingKindWildcard, extractor: rust.NewRustExtractor()},
		{name: "python wildcard", file: "main.py", source: `from alpha import *`, kind: basetypes.ImportBindingKindWildcard, extractor: python.NewPythonExtractor()},
		{name: "python relative wildcard", file: "app/main.py", source: `from .alpha import *`, kind: basetypes.ImportBindingKindWildcard, extractor: python.NewPythonExtractor()},
		{name: "javascript side effect", file: "main.js", source: `import "./setup";`, kind: basetypes.ImportBindingKindSideEffect, extractor: javascript.NewJavaScriptExtractor()},
		{name: "javascript dynamic", file: "main.js", source: `const api = import("./api");`, kind: basetypes.ImportBindingKindDynamic, extractor: javascript.NewJavaScriptExtractor()},
		{name: "javascript re-export", file: "main.js", source: `export { run } from "./api";`, kind: basetypes.ImportBindingKindReExport, extractor: javascript.NewJavaScriptExtractor()},
		{name: "typescript side effect", file: "main.ts", source: `import "./setup";`, kind: basetypes.ImportBindingKindSideEffect, extractor: typescript.NewTypeScriptExtractor()},
		{name: "typescript dynamic", file: "main.ts", source: `const api = import("./api");`, kind: basetypes.ImportBindingKindDynamic, extractor: typescript.NewTypeScriptExtractor()},
		{name: "typescript re-export", file: "main.ts", source: `export { run } from "./api";`, kind: basetypes.ImportBindingKindReExport, extractor: typescript.NewTypeScriptExtractor()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extractor.Extract(test.file, []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, fact := range result.ImportBindingFacts {
				if fact.BindingKind == test.kind && fact.ImportSiteID != "" && fact.RawImportPath != "" {
					return
				}
			}
			t.Fatalf("missing complete %s binding: %+v", test.kind, result.ImportBindingFacts)
		})
	}
}

// TestImportBindingSiteIdentity verifies statement grouping is independent from binding cardinality.
func TestImportBindingSiteIdentity(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantShared bool
	}{
		{name: "same statement", source: `import { a, b } from "./pkg";`, wantShared: true},
		{name: "same line statements", source: `import { a } from "./pkg"; import { b } from "./pkg";`, wantShared: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := typescript.NewTypeScriptExtractor().Extract("src/main.ts", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.ImportBindingFacts) != 2 {
				t.Fatalf("bindings=%+v", result.ImportBindingFacts)
			}
			shared := result.ImportBindingFacts[0].ImportSiteID == result.ImportBindingFacts[1].ImportSiteID
			if shared != test.wantShared {
				t.Fatalf("site identities=%q,%q shared=%v", result.ImportBindingFacts[0].ImportSiteID, result.ImportBindingFacts[1].ImportSiteID, shared)
			}
		})
	}
}
