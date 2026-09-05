package languages_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	clang "github.com/winezer0/parser/languages/c_lang"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/rust"
)

func TestSameLineBindingsRemainDistinctAcrossLanguages(t *testing.T) {
	tests := []struct {
		name      string
		file      string
		source    string
		extractor basetypes.Extractor
	}{
		{name: "c", file: "same_line.c", source: `void first(int e){int x=e;} void second(int e){int x=e;}`, extractor: clang.NewCExtractor()},
		{name: "cpp", file: "same_line.cpp", source: `void first(int e){int x=e;} void second(int e){int x=e;}`, extractor: cpp.NewCppExtractor()},
		{name: "csharp", file: "same_line.cs", source: `class A { void First(int e){int x=e;} void Second(int e){int x=e;} }`, extractor: csharp.NewCSharpExtractor()},
		{name: "java", file: "same_line.java", source: `class A { void first(int e){int x=e;} void second(int e){int x=e;} }`, extractor: java.NewJavaExtractor()},
		{name: "kotlin", file: "same_line.kt", source: `fun first(e:Int){val x=e}; fun second(e:Int){val x=e}`, extractor: kotlin.NewKotlinExtractor()},
		{name: "php", file: "same_line.php", source: `<?php function first($e){$x=$e;} function second($e){$x=$e;}`, extractor: php.NewPHPExtractor()},
		{name: "rust", file: "same_line.rs", source: `fn first(e:i32){let x=e;} fn second(e:i32){let x=e;}`, extractor: rust.NewRustExtractor()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.extractor.Extract(test.file, []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			assertDistinctOwnedBindings(t, result, basetypes.KindParam, "e")
			assertDistinctOwnedBindings(t, result, basetypes.KindLocal, "x")
		})
	}
}

func assertDistinctOwnedBindings(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) {
	t.Helper()
	bindings := make(map[string]bool)
	owners := make(map[string]map[string]bool)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			bindings[node.ID] = true
		}
	}
	for _, edge := range result.Edges {
		if edge == nil || (edge.Kind != basetypes.EdgeParamOf && edge.Kind != basetypes.EdgeMemberOf) || !bindings[edge.From] {
			continue
		}
		if owners[edge.From] == nil {
			owners[edge.From] = make(map[string]bool)
		}
		owners[edge.From][edge.To] = true
	}
	if len(bindings) != 2 || len(owners) != 2 {
		t.Fatalf("%s %q bindings=%v owners=%v, want two distinct owned bindings", kind, name, bindings, owners)
	}
	for bindingID, ownerSet := range owners {
		if len(ownerSet) != 1 {
			t.Fatalf("binding %q owners=%v, want one", bindingID, ownerSet)
		}
	}
}
