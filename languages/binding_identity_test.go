package languages_test

import (
	"sort"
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

func TestBindingIdentityAndOwnershipAcrossLanguages(t *testing.T) {
	tests := []struct {
		name      string
		file      string
		source    string
		extractor basetypes.Extractor
	}{
		{name: "c", file: "same_line.c", source: `void first(int e){int x=e;} void second(int e){int x=e;}`, extractor: clang.NewCExtractor()},
		{name: "cpp", file: "same_line.cpp", source: `void first(int e){int x=e;} void second(int e){int x=e;}`, extractor: cpp.NewCppExtractor()},
		{name: "csharp", file: "same_line.cs", source: `class A { void First(int e){int x=e;} void Second(int e){int x=e;} }`, extractor: csharp.NewCSharpExtractor()},
		{name: "go", file: "scoped.go", source: "package p\nfunc first(e int) int { x := e; return x }\nfunc second(e int) int { x := e; return x }", extractor: golanglang.NewGoExtractor()},
		{name: "java", file: "same_line.java", source: `class A { void first(int e){int x=e;} void second(int e){int x=e;} }`, extractor: java.NewJavaExtractor()},
		{name: "javascript", file: "same_line.js", source: `function first(e){let x=e;} function second(e){let x=e;}`, extractor: javascript.NewJavaScriptExtractor()},
		{name: "kotlin", file: "same_line.kt", source: `fun first(e:Int){val x=e}; fun second(e:Int){val x=e}`, extractor: kotlin.NewKotlinExtractor()},
		{name: "php", file: "same_line.php", source: `<?php function first($e){$x=$e;} function second($e){$x=$e;}`, extractor: php.NewPHPExtractor()},
		{name: "python", file: "scoped.py", source: "def first(e):\n    x=e\n    return x\ndef second(e):\n    x=e\n    return x\n", extractor: python.NewPythonExtractor()},
		{name: "rust", file: "same_line.rs", source: `fn first(e:i32){let x=e;} fn second(e:i32){let x=e;}`, extractor: rust.NewRustExtractor()},
		{name: "typescript", file: "same_line.ts", source: `function first(e:number){let x=e;} function second(e:number){let x=e;}`, extractor: typescript.NewTypeScriptExtractor()},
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

func TestJavaScriptAndTypeScriptArgumentTargetsAreCanonical(t *testing.T) {
	tests := []struct {
		name, file, source string
		extractor          basetypes.Extractor
	}{
		{name: "javascript", file: "call.js", source: "function sink(value) {} function driver(input) { sink(input); }", extractor: javascript.NewJavaScriptExtractor()},
		{name: "typescript", file: "call.ts", source: "function sink(value: string) {} function driver(input: string) { sink(input); }", extractor: typescript.NewTypeScriptExtractor()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.extractor.Extract(tt.file, []byte(tt.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var inputID string
			for _, node := range result.Nodes {
				if node != nil && node.Kind == basetypes.KindParam && node.Name == "input" {
					inputID = node.ID
				}
			}
			if inputID == "" {
				t.Fatal("missing input parameter")
			}
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeArgOf || edge.From != inputID {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Name != "sink" || target.NodeKind != basetypes.KindFunction || target.ToNodeID() != edge.To {
					t.Fatalf("non-canonical argument target: %q, parsed=%#v", edge.To, target)
				}
				if edge.Meta[basetypes.MetaArgIndex] != 1 {
					t.Fatalf("argument index = %#v, want 1", edge.Meta[basetypes.MetaArgIndex])
				}
				return
			}
			t.Fatal("missing input-to-sink argument edge")
		})
	}
}

func assertDistinctOwnedBindings(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) {
	t.Helper()
	bindings := make([]*basetypes.Node, 0, 2)
	bindingIDs := make(map[string]bool)
	callables := make([]*basetypes.Node, 0, 2)
	owners := make(map[string]map[string]bool)
	for _, node := range result.Nodes {
		if node != nil && node.Kind == kind && node.Name == name {
			identity := basetypes.ToNodeFromID(node.ID)
			if identity.StartLine != node.StartLine || identity.StartCol != node.StartCol || node.StartCol <= 0 {
				t.Fatalf("binding %q identity position=(%d,%d), node position=(%d,%d)", node.ID, identity.StartLine, identity.StartCol, node.StartLine, node.StartCol)
			}
			bindings = append(bindings, node)
			bindingIDs[node.ID] = true
		}
		if node != nil && (node.Name == "first" || node.Name == "second" || node.Name == "First" || node.Name == "Second") &&
			(node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
			callables = append(callables, node)
		}
	}
	ownershipKind := basetypes.EdgeMemberOf
	if kind == basetypes.KindParam {
		ownershipKind = basetypes.EdgeParamOf
	}
	wrongOwnershipKind := basetypes.EdgeParamOf
	if kind == basetypes.KindParam {
		wrongOwnershipKind = basetypes.EdgeMemberOf
	}
	for _, edge := range result.Edges {
		if edge == nil || !bindingIDs[edge.From] {
			continue
		}
		if edge.Kind == wrongOwnershipKind {
			t.Fatalf("binding %q uses forbidden ownership edge %q", edge.From, edge.Kind)
		}
		if edge.Kind != ownershipKind {
			continue
		}
		if owners[edge.From] == nil {
			owners[edge.From] = make(map[string]bool)
		}
		owners[edge.From][edge.To] = true
	}
	if len(bindings) != 2 || len(callables) != 2 || len(owners) != 2 {
		t.Fatalf("%s %q bindings=%v owners=%v, want two distinct owned bindings", kind, name, bindings, owners)
	}
	for bindingID, ownerSet := range owners {
		if len(ownerSet) != 1 {
			t.Fatalf("binding %q owners=%v, want one", bindingID, ownerSet)
		}
	}
	sort.Slice(bindings, func(i, j int) bool { return nodeBefore(bindings[i], bindings[j]) })
	sort.Slice(callables, func(i, j int) bool { return nodeBefore(callables[i], callables[j]) })
	for i := range bindings {
		if !owners[bindings[i].ID][callables[i].ID] {
			t.Fatalf("binding %q owner=%v, want %q", bindings[i].ID, owners[bindings[i].ID], callables[i].ID)
		}
	}
}

func nodeBefore(left, right *basetypes.Node) bool {
	if left.StartLine != right.StartLine {
		return left.StartLine < right.StartLine
	}
	return left.StartCol < right.StartCol
}
