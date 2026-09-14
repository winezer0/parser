package languages_test

import (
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
	"github.com/winezer0/parser/modelutils/callable"
	"github.com/winezer0/parser/pipeline"
)

func TestCallableDeclarationAttributesAcrossLanguages(t *testing.T) {
	tests := []struct {
		name         string
		file         string
		source       string
		newPipe      func() *pipeline.ExtractPipeline
		nodeKind     basetypes.NodeKind
		nodeName     string
		visibility   string
		static       bool
		exported     bool
		constructor  bool
		accessScope  string
		accessRoot   string
		friendOwners []string
	}{
		{name: "csharp private static", file: "Program.cs", source: "class Program { private static void Run() {} }", newPipe: csharp.NewCSharpExtractor, nodeKind: basetypes.KindMethod, nodeName: "Run", visibility: basetypes.VisibilityPrivate, static: true},
		{name: "csharp protected internal", file: "Program.cs", source: "class Program { protected internal void Run() {} }", newPipe: csharp.NewCSharpExtractor, nodeKind: basetypes.KindMethod, nodeName: "Run", visibility: basetypes.VisibilityProtectedInternal},
		{name: "csharp private protected", file: "Program.cs", source: "class Program { private protected void Run() {} }", newPipe: csharp.NewCSharpExtractor, nodeKind: basetypes.KindMethod, nodeName: "Run", visibility: basetypes.VisibilityPrivateProtected, accessScope: basetypes.AccessScopeAssembly},
		{name: "c file static", file: "main.c", source: "static void run(void) {}", newPipe: c_lang.NewCExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPrivate, accessScope: basetypes.AccessScopeFile},
		{name: "cpp file static", file: "main.cpp", source: "static void run() {}", newPipe: cpp.NewCppExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPrivate, accessScope: basetypes.AccessScopeFile},
		{name: "cpp anonymous namespace", file: "main.cpp", source: "namespace { void run() {} }", newPipe: cpp.NewCppExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPrivate, accessScope: basetypes.AccessScopeFile},
		{name: "cpp private method", file: "main.cpp", source: "class Service { void run() {} };", newPipe: cpp.NewCppExtractor, nodeKind: basetypes.KindMethod, nodeName: "run", visibility: basetypes.VisibilityPrivate},
		{name: "cpp public method", file: "main.cpp", source: "class Service { public: void run() {} };", newPipe: cpp.NewCppExtractor, nodeKind: basetypes.KindMethod, nodeName: "run", visibility: basetypes.VisibilityPublic},
		{name: "cpp friend type", file: "main.cpp", source: "class Service { friend class Helper; private: void run() {} };", newPipe: cpp.NewCppExtractor, nodeKind: basetypes.KindType, nodeName: "Service", friendOwners: []string{"Helper"}},
		{name: "go exported function", file: "main.go", source: "package main\nfunc Run() {}", newPipe: golang.NewGoExtractor, nodeKind: basetypes.KindFunction, nodeName: "Run", visibility: basetypes.VisibilityPublic},
		{name: "go package function", file: "main.go", source: "package main\nfunc run() {}", newPipe: golang.NewGoExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPrivate, accessScope: basetypes.AccessScopePackage},
		{name: "java package method", file: "Main.java", source: "class Main { void run() {} }", newPipe: java.NewJavaExtractor, nodeKind: basetypes.KindMethod, nodeName: "run", visibility: basetypes.VisibilityPackage, accessScope: basetypes.AccessScopePackage},
		{name: "kotlin internal function", file: "Main.kt", source: "internal fun run() {}", newPipe: kotlin.NewKotlinExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityInternal, accessScope: basetypes.AccessScopeCompilationModule},
		{name: "kotlin private function", file: "Main.kt", source: "private fun run() {}", newPipe: kotlin.NewKotlinExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPrivate, accessScope: basetypes.AccessScopeFile},
		{name: "php protected static", file: "main.php", source: "<?php class Service { protected static function run() {} }", newPipe: php.NewPHPExtractor, nodeKind: basetypes.KindMethod, nodeName: "run", visibility: basetypes.VisibilityProtected, static: true},
		{name: "php constructor", file: "main.php", source: "<?php class Service { public function __construct() {} }", newPipe: php.NewPHPExtractor, nodeKind: basetypes.KindMethod, nodeName: "__construct", visibility: basetypes.VisibilityPublic, constructor: true},
		{name: "typescript exported function", file: "main.ts", source: "export function run(): void {}", newPipe: typescript.NewTypeScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "typescript exported arrow", file: "main.ts", source: "export const run = (): void => {}", newPipe: typescript.NewTypeScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "typescript named export", file: "main.ts", source: "function run(): void {} export { run }", newPipe: typescript.NewTypeScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript exported function", file: "main.js", source: "export function run() {}", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript named export", file: "main.js", source: "function run() {} export { run }", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript commonjs export", file: "main.js", source: "function run() {} module.exports = run", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript commonjs named alias", file: "main.js", source: "function run() {} exports.execute = run", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript commonjs object shorthand", file: "main.js", source: "function run() {} module.exports = { run }", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript commonjs object alias", file: "main.js", source: "function run() {} module.exports = { execute: run }", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, exported: true},
		{name: "javascript commonjs comment ignored", file: "main.js", source: "function run() {} // module.exports = run", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", accessScope: basetypes.AccessScopeModule},
		{name: "javascript commonjs string ignored", file: "main.js", source: "function run() {} const text = 'module.exports = run'", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", accessScope: basetypes.AccessScopeModule},
		{name: "javascript unexported function", file: "main.js", source: "function run() {}", newPipe: javascript.NewJavaScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", accessScope: basetypes.AccessScopeModule},
		{name: "typescript unexported function", file: "main.ts", source: "function run(): void {}", newPipe: typescript.NewTypeScriptExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", accessScope: basetypes.AccessScopeModule},
		{name: "python function", file: "main.py", source: "def run():\n    pass\n", newPipe: python.NewPythonExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic},
		{name: "rust public function", file: "main.rs", source: "pub fn run() {}", newPipe: rust.NewRustExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic},
		{name: "rust crate function", file: "main.rs", source: "pub(crate) fn run() {}", newPipe: rust.NewRustExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityInternal, accessScope: basetypes.AccessScopeCrate},
		{name: "rust super function", file: "api/service.rs", source: "pub(super) fn run() {}", newPipe: rust.NewRustExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, accessScope: basetypes.AccessScopeDirectorySubtree, accessRoot: basetypes.AccessRootParentModule},
		{name: "rust in function", file: "api/service.rs", source: "pub(in crate::api) fn run() {}", newPipe: rust.NewRustExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, accessScope: basetypes.AccessScopeDirectorySubtree, accessRoot: basetypes.AccessRootCratePrefix + "api"},
		{name: "rust in parent function", file: "api/service.rs", source: "pub(in super::shared) fn run() {}", newPipe: rust.NewRustExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPublic, accessScope: basetypes.AccessScopeDirectorySubtree, accessRoot: basetypes.AccessRootParentPrefix + "shared"},
		{name: "rust private function", file: "api/service.rs", source: "fn run() {}", newPipe: rust.NewRustExtractor, nodeKind: basetypes.KindFunction, nodeName: "run", visibility: basetypes.VisibilityPrivate, accessScope: basetypes.AccessScopeDirectorySubtree, accessRoot: basetypes.AccessRootCurrentModule},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.newPipe().Extract(tt.file, []byte(tt.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found *basetypes.Node
			for _, node := range result.Nodes {
				if node != nil && node.Kind == tt.nodeKind && node.Name == tt.nodeName {
					found = node
					break
				}
			}
			if found == nil {
				t.Fatalf("callable %s not extracted", tt.nodeName)
			}
			if got, _ := found.Meta[basetypes.MetaVisibility].(string); got != tt.visibility {
				t.Fatalf("visibility = %q, want %q", got, tt.visibility)
			}
			boundaries := callable.AccessBoundaries(found)
			var gotScope basetypes.AccessBoundaryScope
			gotRoot := ""
			if len(boundaries) == 1 {
				gotScope, gotRoot = boundaries[0].Scope, boundaries[0].Root
			}
			if got := string(gotScope); got != tt.accessScope {
				t.Fatalf("access scope = %q, want %q", got, tt.accessScope)
			}
			if got := gotRoot; got != tt.accessRoot {
				t.Fatalf("access root = %q, want %q", got, tt.accessRoot)
			}
			if tt.friendOwners != nil {
				got, _ := found.Meta[basetypes.MetaFriendOwners].([]string)
				if len(got) != 1 || got[0] != tt.friendOwners[0] {
					t.Fatalf("friend owners = %#v, want %#v", got, tt.friendOwners)
				}
			}
			assertCallableBool(t, found, basetypes.MetaIsStatic, tt.static)
			assertCallableBool(t, found, basetypes.MetaIsExported, tt.exported)
			if (tt.file == "main.js" || tt.file == "main.ts") && found.Kind == basetypes.KindFunction {
				if _, ok := found.Meta[basetypes.MetaIsExported].(bool); !ok {
					t.Fatal("is_exported fact is missing")
				}
			}
			assertCallableBool(t, found, basetypes.MetaIsConstructor, tt.constructor)
		})
	}
}

func assertCallableBool(t *testing.T, node *basetypes.Node, key string, want bool) {
	t.Helper()
	got, _ := node.Meta[key].(bool)
	if got != want {
		t.Fatalf("%s = %t, want %t", key, got, want)
	}
}

// TestCallableComplexityAcrossLanguages verifies the shared complexity contract.
func TestCallableComplexityAcrossLanguages(t *testing.T) {
	tests := []struct {
		name, file, source, nodeName string
		newPipe                      func() *pipeline.ExtractPipeline
	}{
		{"c", "main.c", "int run(int x) { if (x) return 1; return 0; }", "run", c_lang.NewCExtractor},
		{"cpp", "main.cpp", "int run(int x) { if (x) return 1; return 0; }", "run", cpp.NewCppExtractor},
		{"csharp", "Main.cs", "class Main { int Run(int x) { if (x > 0) return 1; return 0; } }", "Run", csharp.NewCSharpExtractor},
		{"go", "main.go", "package main\nfunc run(x int) int { if x > 0 { return 1 }; return 0 }", "run", golang.NewGoExtractor},
		{"java", "Main.java", "class Main { int run(int x) { if (x > 0) return 1; return 0; } }", "run", java.NewJavaExtractor},
		{"javascript", "main.js", "function run(x) { if (x > 0) return 1; return 0; }", "run", javascript.NewJavaScriptExtractor},
		{"kotlin", "Main.kt", "fun run(x: Int): Int { if (x > 0) return 1; return 0 }", "run", kotlin.NewKotlinExtractor},
		{"php", "main.php", "<?php function run($x) { if ($x > 0) return 1; return 0; }", "run", php.NewPHPExtractor},
		{"python", "main.py", "def run(x):\n    if x > 0:\n        return 1\n    return 0\n", "run", python.NewPythonExtractor},
		{"rust", "main.rs", "fn run(x: i32) -> i32 { if x > 0 { return 1; } 0 }", "run", rust.NewRustExtractor},
		{"typescript", "main.ts", "function run(x: number): number { if (x > 0) return 1; return 0; }", "run", typescript.NewTypeScriptExtractor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.newPipe().Extract(tt.file, []byte(tt.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var found *basetypes.Node
			for _, node := range result.Nodes {
				if node != nil && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) && node.Name == tt.nodeName {
					found = node
					break
				}
			}
			if found == nil {
				t.Fatalf("callable %s not extracted", tt.nodeName)
			}
			if got := found.Meta[basetypes.MetaComplexity]; got != 2 {
				t.Fatalf("complexity = %#v, want 2", got)
			}
			if got := found.Meta[basetypes.MetaCognitive]; got != 1 {
				t.Fatalf("cognitive = %#v, want 1", got)
			}
			if got := found.Meta[basetypes.MetaLoopDepth]; got != 0 {
				t.Fatalf("loop depth = %#v, want 0", got)
			}
			if lines, ok := found.Meta[basetypes.MetaLinesOfCode].(int); !ok || lines < 1 {
				t.Fatalf("lines of code = %#v", found.Meta[basetypes.MetaLinesOfCode])
			}
		})
	}
}
