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
	"github.com/winezer0/parser/pipeline"
)

// TestFieldReadWriteContractAcrossLanguages checks exact field facts across value-flow modes.
func TestFieldReadWriteContractAcrossLanguages(t *testing.T) {
	tests := []struct {
		name, file, source, owner, field string
		readLine, writeLine              int
		readCol, writeCol                int
		extractor                        func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{name: "c", file: "access.c", owner: "run", field: "x", readLine: 3, writeLine: 4, readCol: 10, writeCol: 2, extractor: clang.NewCExtractorWithOptions,
			source: "struct Item { int x; };\nvoid run(struct Item *p) {\n int y = p->x;\n p->x = 1;\n}"},
		{name: "cpp", file: "access.cpp", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 10, writeCol: 2, extractor: cpp.NewCppExtractorWithOptions,
			source: "class Item { public: int x; };\nvoid run() {\n Item p;\n int y = p.x;\n p.x = 1;\n}"},
		{name: "csharp", file: "access.cs", owner: "Run", field: "x", readLine: 4, writeLine: 5, readCol: 10, writeCol: 2, extractor: csharp.NewCSharpExtractorWithOptions,
			source: "public class Item { public int x; }\npublic class Runner { public int Run() {\n Item p = null;\n int y = p.x;\n p.x = 1; return y;\n} }"},
		{name: "go", file: "access.go", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 7, writeCol: 2, extractor: golanglang.NewGoExtractorWithOptions,
			source: "package p\ntype Item struct { x int }\nfunc run(p *Item) {\n y := p.x\n p.x = 1\n _ = y\n}"},
		{name: "java", file: "Access.java", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 6, writeCol: 2, extractor: java.NewJavaExtractorWithOptions,
			source: "class Item { int x; }\nclass Runner { int run(Item p) {\n int y;\n y = p.x;\n p.x = 1; return y;\n} }"},
		{name: "javascript", file: "access.js", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 12, writeCol: 2, extractor: javascript.NewJavaScriptExtractorWithOptions,
			source: "class Item { x = 0; }\nfunction run() {\n const p = new Item();\n const y = p.x;\n p.x = 1;\n}"},
		{name: "kotlin", file: "access.kt", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 10, writeCol: 2, extractor: kotlin.NewKotlinExtractorWithOptions,
			source: "class Item(var x: Int)\nfun run(p: Item) {\n val ignored = 0\n val y = p.x\n p.x = 1\n}"},
		{name: "php", file: "access.php", owner: "run", field: "x", readLine: 5, writeLine: 6, readCol: 7, writeCol: 2, extractor: php.NewPHPExtractorWithOptions,
			source: "<?php\nclass Item { public int $x; }\nfunction run() {\n $p = new Item();\n $y = $p->x;\n $p->x = 1;\n}"},
		{name: "python", file: "access.py", owner: "run", field: "x", readLine: 5, writeLine: 6, readCol: 13, writeCol: 9, extractor: python.NewPythonExtractorWithOptions,
			source: "class Item:\n    def run(self):\n        self.x = 0\n        y = 1\n        y = self.x\n        self.x = 1\n"},
		{name: "rust", file: "access.rs", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 10, writeCol: 2, extractor: rust.NewRustExtractorWithOptions,
			source: "struct Item { x: i32 }\nimpl Item { fn run(&mut self) {\n let ignored = 0;\n let y = self.x;\n self.x = 1;\n} }"},
		{name: "typescript", file: "access.ts", owner: "run", field: "x", readLine: 4, writeLine: 5, readCol: 6, writeCol: 2, extractor: typescript.NewTypeScriptExtractorWithOptions,
			source: "class Item { x = 0; }\nfunction run(p: Item) {\n let y: number;\n y = p.x;\n p.x = 1;\n}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
			}{
				{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
				{name: "base", options: pipeline.DefaultExtractOptions()},
				{name: "full", options: pipeline.FullValueFlowOptions()},
				{name: "full-only", options: pipeline.ExtractOptions{
					EnabledStages:  map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
					DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
				}},
				{name: "full-only-unselected", options: pipeline.ExtractOptions{
					EnabledStages:           map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true},
					DisabledStages:          map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true},
					FullValueFlowCandidates: []string{(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "not_selected", FilePath: "absent", IsResolved: true}).ToNodeID()},
				}},
			} {
				t.Run(mode.name, func(t *testing.T) {
					result, err := tc.extractor(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					ownerID := ""
					for _, node := range result.Nodes {
						if node.Name == tc.owner && (node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod) {
							if ownerID != "" {
								t.Fatalf("multiple callable owners named %q", tc.owner)
							}
							ownerID = node.ID
						}
					}
					if ownerID == "" {
						t.Fatalf("missing callable owner %q", tc.owner)
					}
					seen := map[basetypes.EdgeKind]int{}
					targets := map[basetypes.EdgeKind]string{}
					allFieldFacts := 0
					for _, edge := range result.Edges {
						if edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
							continue
						}
						if edge.From == ownerID && (edge.Line == tc.readLine || edge.Line == tc.writeLine) && basetypes.ToNodeFromID(edge.To).NodeKind == basetypes.KindField {
							allFieldFacts++
						}
						if edge.From != ownerID || basetypes.ToNodeFromID(edge.To).Name != tc.field {
							continue
						}
						line := tc.readLine
						if edge.Kind == basetypes.EdgeWrites {
							line = tc.writeLine
						}
						if edge.Line != line {
							if edge.Line == tc.readLine || edge.Line == tc.writeLine {
								t.Errorf("field access has wrong direction: %#v", edge)
							}
							continue
						}
						seen[edge.Kind]++
						targets[edge.Kind] = edge.To
						col := tc.readCol
						if edge.Kind == basetypes.EdgeWrites {
							col = tc.writeCol
						}
						if edge.SourceFile != tc.file || edge.SourceCol != col || basetypes.ToNodeFromID(edge.To).NodeKind != basetypes.KindField {
							t.Errorf("field access identity = %#v, want file %q col %d field target", edge, tc.file, col)
						}
					}
					if seen[basetypes.EdgeReads] != 1 || seen[basetypes.EdgeWrites] != 1 {
						t.Errorf("field facts = %#v, want one read and one write", seen)
					}
					if allFieldFacts != 2 {
						t.Errorf("all field facts at access sites = %d, want 2", allFieldFacts)
					}
					if targets[basetypes.EdgeReads] != targets[basetypes.EdgeWrites] {
						t.Errorf("read and write target different field nodes: %#v", targets)
					}
				})
			}
		})
	}
}
