package languages_test

import (
	"io"
	"strings"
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

func TestDeclaredTypeContractAcrossLanguages(t *testing.T) {
	tests := []struct {
		name, file, source string
		extractor          basetypes.Extractor
		wantSlot           bool
	}{
		{name: "c", file: "types.c", source: "typedef struct User User; User named(User value) { return value; } void composite(User values[10]) {}", extractor: clang.NewCExtractor(), wantSlot: true},
		{name: "cpp", file: "types.cpp", source: "struct User {}; User named(User value) { return value; } void composite(User values[10]) {}", extractor: cpp.NewCppExtractor(), wantSlot: true},
		{name: "csharp", file: "Types.cs", source: "class User {} class Types { User Named(User value) => value; void Composite((User, User) value) {} }", extractor: csharp.NewCSharpExtractor(), wantSlot: true},
		{name: "go", file: "types.go", source: "package demo\ntype User struct{}\nfunc named(value User) User { return value }\nfunc composite(value []User) {}", extractor: golanglang.NewGoExtractor(), wantSlot: true},
		{name: "java", file: "Types.java", source: "class User {} class Types { User named(User value) { return value; } void composite(User[] value) {} }", extractor: java.NewJavaExtractor(), wantSlot: true},
		{name: "javascript", file: "types.js", source: "function named(value) { return value; }", extractor: javascript.NewJavaScriptExtractor()},
		{name: "kotlin", file: "Types.kt", source: "class User\nfun named(value: User): User = value\nfun composite(value: (User) -> User) {}", extractor: kotlin.NewKotlinExtractor(), wantSlot: true},
		{name: "php", file: "types.php", source: "<?php class User {} function named(User $value): User { return $value; } function composite(User|Exception $value): void {}", extractor: php.NewPHPExtractor(), wantSlot: true},
		{name: "python", file: "types.py", source: "class User: pass\ndef named(value: User) -> User:\n    return value\ndef composite(value: User | Exception):\n    pass\n", extractor: python.NewPythonExtractor(), wantSlot: true},
		{name: "rust", file: "types.rs", source: "struct User; fn named(value: User) -> User { value } fn composite(value: (User, User)) {}", extractor: rust.NewRustExtractor(), wantSlot: true},
		{name: "typescript", file: "types.ts", source: "class User {} function named(value: User): User { return value; } function composite(value: User | Error): void {}", extractor: typescript.NewTypeScriptExtractor(), wantSlot: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if closer, ok := test.extractor.(io.Closer); ok {
				t.Cleanup(func() { _ = closer.Close() })
			}
			result, err := test.extractor.Extract(test.file, []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			assertNoInvalidDeclaredTypeTarget(t, result)
			if test.name != "javascript" && !hasNamedUserTypeEdge(result) {
				t.Fatal("named User declaration emitted no type edge")
			}
			if test.wantSlot && !hasTargetFreeTypeSlot(result) {
				t.Fatal("explicit composite declaration emitted no TypeSlotFact")
			}
		})
	}
}

func assertNoInvalidDeclaredTypeTarget(t *testing.T, result *basetypes.ExtractionResult) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns) {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.NodeKind == basetypes.KindFunction || target.Name == basetypes.TypeNameAny || strings.ContainsAny(target.Name, "[]|&(),") {
			t.Fatalf("invalid declaration edge: %#v", edge)
		}
	}
}

func hasNamedUserTypeEdge(result *basetypes.ExtractionResult) bool {
	for _, edge := range result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeTypedAs && edge.Kind != basetypes.EdgeReturns) {
			continue
		}
		if basetypes.ToNodeFromID(edge.To).Name == "User" {
			return true
		}
	}
	return false
}

func hasTargetFreeTypeSlot(result *basetypes.ExtractionResult) bool {
	for _, node := range result.Nodes {
		if node == nil || node.Meta == nil {
			continue
		}
		if slots, ok := node.Meta[basetypes.MetaTypeSlots].([]basetypes.TypeSlotFact); ok && len(slots) > 0 {
			return true
		}
	}
	return false
}
