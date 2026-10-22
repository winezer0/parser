package tests_test

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/direct/mybatis"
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
	"github.com/winezer0/parser/tsmgr"
)

// TestDeclarationOwnershipAcrossExtractors verifies ownership without indexer repair.
func TestDeclarationOwnershipAcrossExtractors(t *testing.T) {
	tests := []struct {
		file        string
		source      string
		extractor   basetypes.Extractor
		declaration string
	}{
		{"sample.c", "struct Thing { int value; }; int run(int input) { int local = input; return local; }", c_lang.NewCExtractor(), "run"},
		{"sample.cpp", "class Thing { public: int value; int run(int input) { int local = input; return local; } };", cpp.NewCppExtractor(), "run"},
		{"sample.cs", "class Thing { int value; int Run(int input) { int local = input; return local; } }", csharp.NewCSharpExtractor(), "Run"},
		{"sample.go", "package sample\ntype Thing struct { Value int }\nfunc run(input int) int { local := input; return local }", golang.NewGoExtractor(), "run"},
		{"Sample.java", "class Thing { int value; int run(int input) { int local = input; return local; } }", java.NewJavaExtractor(), "run"},
		{"sample.js", "class Thing { run(input) { let local = input; return local; } }", javascript.NewJavaScriptExtractor(), "run"},
		{"sample.kt", "class Thing { fun run(input: Int): Int { val local = input; return local } }", kotlin.NewKotlinExtractor(), "run"},
		{"sample.php", "<?php class Thing { public $value; public function run($input) { $local = $input; return $local; } }", php.NewPHPExtractor(), "run"},
		{"sample.py", "class Thing:\n    def run(self, input):\n        local = input\n        return local\n", python.NewPythonExtractor(), "run"},
		{"sample.rs", "struct Thing { value: i32 } fn run(input: i32) -> i32 { let local = input; local }", rust.NewRustExtractor(), "run"},
		{"sample.ts", "class Thing { value: number; run(input: number): number { let local = input; return local; } }", typescript.NewTypeScriptExtractor(), "run"},
		{"sample.xml", "<mapper namespace=\"Thing\"><sql id=\"columns\">id</sql><resultMap id=\"mapping\" type=\"Thing\"/><select id=\"run\" resultMap=\"mapping\">SELECT id FROM things</select></mapper>", mybatis.NewMyBatisExtractor(), "run"},
	}
	registry := tsmgr.NewRegistry()
	if err := registry.RegisterAll(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := registry.Close(); err != nil {
			t.Error(err)
		}
	})
	covered := make([]string, 0, len(tests))
	for _, tt := range tests {
		covered = append(covered, tt.extractor.Language())
	}
	sort.Strings(covered)
	if registered := registry.SupportedLanguages(); !reflect.DeepEqual(covered, registered) {
		t.Fatalf("ownership cases %v do not cover registered extractors %v", covered, registered)
	}
	for _, tt := range tests {
		t.Run(tt.extractor.Language(), func(t *testing.T) {
			var baseline []string
			for _, class := range []basetypes.ModuleClass{basetypes.ModuleUnknown, basetypes.ModuleLocalProject, basetypes.ModuleWorkspace, basetypes.ModuleStandardLibrary, basetypes.ModuleSystem, basetypes.ModuleDependency, basetypes.ModuleGenerated} {
				t.Run(fmt.Sprint(class), func(t *testing.T) {
					pc := &basetypes.ParserContext{Module: &basetypes.ModuleContext{ModuleClass: class}}
					result, err := tt.extractor.Extract(tt.file, []byte(tt.source), pc)
					if err != nil {
						t.Fatal(err)
					}
					assertDeclarationOwnership(t, result, tt.file, tt.declaration, class)
					identities := extractionNodeIDs(result)
					if baseline == nil {
						baseline = identities
					} else if !reflect.DeepEqual(identities, baseline) {
						t.Fatalf("module ownership changed node identities: %v != %v", identities, baseline)
					}
				})
			}
		})
	}
}

// extractionNodeIDs returns the full sorted identity set without module classification.
func extractionNodeIDs(result *basetypes.ExtractionResult) []string {
	ids := make([]string, 0, len(result.Nodes))
	for _, node := range result.Nodes {
		ids = append(ids, node.ID)
	}
	sort.Strings(ids)
	return ids
}

// assertDeclarationOwnership checks all produced declarations and a named callable.
func assertDeclarationOwnership(t *testing.T, result *basetypes.ExtractionResult, file, declaration string, class basetypes.ModuleClass) {
	t.Helper()
	found := false
	for _, node := range result.Nodes {
		if node.FilePath != file || node.ResolutionState == basetypes.ResolutionExternal {
			continue
		}
		if node.ModuleClass != class {
			t.Errorf("%s %s: class = %v, want %v", node.Kind, node.Name, node.ModuleClass, class)
		}
		if node.Name == declaration {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing declaration %s", declaration)
	}
}
