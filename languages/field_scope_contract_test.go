package languages_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/cpp"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/python"
	"github.com/winezer0/parser/pipeline"
)

type fieldScopeSite struct {
	owner, receiver string
	line, col       int
	resolved        bool
}

// TestFieldReceiverScopeAcrossModes keeps reused local names and unknown receivers separate.
func TestFieldReceiverScopeAcrossModes(t *testing.T) {
	for _, tc := range []struct {
		name, file, source, field string
		sites                     []fieldScopeSite
		extract                   func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{
			name: "cpp", file: "scope.cpp", field: "x", extract: cpp.NewCppExtractorWithOptions,
			source: "class A { public: int x; };\nclass B { public: int x; };\nvoid first() {\n A p;\n p.x += 1;\n}\nvoid second() {\n B p;\n p.x += 1;\n}\nvoid third() {\n Mystery p;\n p.x += 1;\n}\n",
			sites:  []fieldScopeSite{{"first", "A", 5, 2, true}, {"second", "B", 9, 2, true}, {"third", "*", 13, 2, false}},
		},
		{
			name: "csharp", file: "scope.cs", field: "x", extract: csharp.NewCSharpExtractorWithOptions,
			source: "class A { public int x; }\nclass B { public int x; }\nclass Runner {\n void First() {\n  A p = null;\n  p.x += 1;\n }\n void Second() {\n  B p = null;\n  p.x += 1;\n }\n void Third() {\n  Mystery p = null;\n  p.x += 1;\n }\n}\n",
			sites:  []fieldScopeSite{{"First", "A", 6, 3, true}, {"Second", "B", 10, 3, true}, {"Third", "Mystery", 14, 3, false}},
		},
		{
			name: "python", file: "scope.py", field: "x", extract: python.NewPythonExtractorWithOptions,
			source: "class A: pass\nclass B: pass\ndef first():\n    p: A = A()\n    p.x += 1\ndef second():\n    p: B = B()\n    p.x += 1\ndef third():\n    p = unknown\n    p.x += 1\n",
			sites:  []fieldScopeSite{{"first", "A", 5, 5, false}, {"second", "B", 8, 5, false}, {"third", "p", 11, 5, false}},
		},
	} {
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
					result, err := tc.extract(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					assertFieldScopeSites(t, result, tc.file, tc.field, tc.sites)
				})
			}
		})
	}
}

// TestNestedFieldReceiverScopesAcrossModes checks block and nested-callable visibility.
func TestNestedFieldReceiverScopesAcrossModes(t *testing.T) {
	for _, tc := range []struct {
		name, file, source, field string
		sites                     []fieldScopeSite
		extract                   func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{
			name: "cpp", file: "nested.cpp", field: "x", extract: cpp.NewCppExtractorWithOptions,
			source: "class A { public: int x; };\nclass B { public: int x; };\nvoid run() {\n A p;\n p.x += 1;\n {\n  B p;\n  p.x += 1;\n }\n p.x += 1;\n}\n",
			sites:  []fieldScopeSite{{"run", "A", 5, 2, true}, {"run", "B", 8, 3, true}, {"run", "A", 10, 2, true}},
		},
		{
			name: "csharp", file: "nested.cs", field: "x", extract: csharp.NewCSharpExtractorWithOptions,
			source: "class A { public int x; }\nclass B { public int x; }\nclass Runner {\n void Run() {\n  { A p = null;\n    p.x += 1; }\n  { B p = null;\n    p.x += 1; }\n }\n}\n",
			sites:  []fieldScopeSite{{"Run", "A", 6, 5, true}, {"Run", "B", 8, 5, true}},
		},
		{
			name: "python", file: "nested.py", field: "x", extract: python.NewPythonExtractorWithOptions,
			source: "class A: pass\nclass B: pass\ndef outer():\n    p: A = A()\n    def inner():\n        p: B = B()\n        p.x += 1\n    p.x += 1\n",
			sites:  []fieldScopeSite{{"inner", "B", 7, 9, false}, {"outer", "A", 8, 5, false}},
		},
	} {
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
					result, err := tc.extract(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					assertFieldScopeSites(t, result, tc.file, tc.field, tc.sites)
				})
			}
		})
	}
}

// TestPythonCapturedFieldReceiverAcrossModes covers outer, parameter, and module bindings.
func TestPythonCapturedFieldReceiverAcrossModes(t *testing.T) {
	const source = "class A: pass\nclass B: pass\nshared: A = A()\ndef outer():\n    p: B = B()\n    def inner():\n        p.x += 1\n    def typed(p: A):\n        p.x += 1\n    shared.x += 1\n"
	sites := []fieldScopeSite{{"inner", "B", 7, 9, false}, {"typed", "A", 9, 9, false}, {"outer", "A", 10, 5, false}}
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
			result, err := python.NewPythonExtractorWithOptions(mode.options).Extract("captures.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			assertFieldScopeSites(t, result, "captures.py", "x", sites)
		})
	}
}

// TestUnknownFieldReceiverAcrossModes retains access facts without invented receiver types.
func TestUnknownFieldReceiverAcrossModes(t *testing.T) {
	for _, tc := range []struct {
		name, file, source, owner string
		line, col                 int
		extract                   func(pipeline.ExtractOptions) *pipeline.ExtractPipeline
	}{
		{name: "cpp", file: "unknown.cpp", owner: "run", line: 2, col: 14, source: "class P { public: int x; };\nvoid run() { p.x += 1; }\n", extract: cpp.NewCppExtractorWithOptions},
		{name: "csharp", file: "unknown.cs", owner: "Run", line: 2, col: 29, source: "class P { public int x; }\nclass Runner { void Run() { p.x += 1; } }\n", extract: csharp.NewCSharpExtractorWithOptions},
		{name: "python", file: "unknown.py", owner: "run", line: 2, col: 5, source: "def run():\n    p.x += 1\n", extract: python.NewPythonExtractorWithOptions},
	} {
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
					result, err := tc.extract(mode.options).Extract(tc.file, []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					receiver := "p"
					if tc.name == basetypes.LanguageCpp {
						receiver = "*"
					}
					assertFieldScopeSites(t, result, tc.file, "x", []fieldScopeSite{{tc.owner, receiver, tc.line, tc.col, false}})
				})
			}
		})
	}
}

// assertFieldScopeSites verifies exact owner, endpoint, site, and direction for each access.
func assertFieldScopeSites(t *testing.T, result *basetypes.ExtractionResult, file, field string, sites []fieldScopeSite) {
	t.Helper()
	owners, fields := map[string]string{}, map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindField && node.Name == field {
			fields[node.TypeName] = node.ID
		}
	}
	for _, site := range sites {
		if owners[site.owner] == "" {
			t.Errorf("missing owner %q", site.owner)
			continue
		}
		seen := map[basetypes.EdgeKind]int{}
		for _, edge := range result.Edges {
			if edge.Line != site.line || edge.Kind != basetypes.EdgeReads && edge.Kind != basetypes.EdgeWrites {
				continue
			}
			seen[edge.Kind]++
			target := basetypes.ToNodeFromID(edge.To)
			if edge.From != owners[site.owner] || edge.SourceFile != file || edge.SourceCol != site.col || target.NodeKind != basetypes.KindField || target.Name != field || target.TypeName != site.receiver || target.IsResolved != site.resolved {
				t.Errorf("%s line %d %s fact = %#v, target=%#v", site.owner, site.line, edge.Kind, edge, target)
			}
			wantReceiver := any(site.receiver)
			if site.receiver == "p" || site.receiver == "*" {
				wantReceiver = nil
			}
			if site.receiver == "*" && (edge.Meta[basetypes.MetaLexicalName] != "p" || edge.Meta[basetypes.MetaLexicalState] != basetypes.LexicalUnknown || edge.Meta[basetypes.MetaReceiverEvidence] != basetypes.ReceiverEvidenceNone) {
				t.Errorf("%s line %d unknown receiver evidence = %#v", site.owner, site.line, edge.Meta)
			}
			if edge.Meta[basetypes.MetaReceiverType] != wantReceiver {
				t.Errorf("%s line %d receiver metadata = %#v, want %#v", site.owner, site.line, edge.Meta, wantReceiver)
			}
			if site.resolved && edge.To != fields[site.receiver] {
				t.Errorf("%s line %d field target = %q, want %q", site.owner, site.line, edge.To, fields[site.receiver])
			}
		}
		if seen[basetypes.EdgeReads] != 1 || seen[basetypes.EdgeWrites] != 1 {
			t.Errorf("%s line %d facts = %#v, want one read and one write", site.owner, site.line, seen)
		}
	}
}
