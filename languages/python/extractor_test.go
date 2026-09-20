package python

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestExtractFunction(t *testing.T) {
	src := []byte(`def add(a, b):
    return a + b
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var funcNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "add" {
			funcNode = n
			break
		}
	}
	if funcNode == nil {
		t.Fatal("expected function node 'add' not found")
	}
	if funcNode.ArgCount == nil || !funcNode.ArgCount.Contains(2) {
		t.Fatalf("expected arg count 2, got %#v", funcNode.ArgCount)
	}
}

func TestExtractPythonMainGuardFact(t *testing.T) {
	result, err := NewPythonExtractor().Extract("cli.py", []byte("if __name__ == \"__main__\":\n    run()\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) == 0 || result.Nodes[0].Meta[basetypes.MetaScriptEntrypoint] != true {
		t.Fatalf("file metadata = %#v, want script entrypoint fact", result.Nodes[0].Meta)
	}
}

func TestExtractPythonMainFunctionIsNotScriptFact(t *testing.T) {
	result, err := NewPythonExtractor().Extract("library.py", []byte("def main():\n    pass\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) == 0 || result.Nodes[0].Meta[basetypes.MetaScriptEntrypoint] == true {
		t.Fatalf("file metadata = %#v, arbitrary main function must not be a script fact", result.Nodes[0].Meta)
	}
}

func TestExtractCallArgCount(t *testing.T) {
	src := []byte(`def run():
    target(1, 2)
`)
	result, err := NewPythonExtractor().Extract("calls.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		toNode := basetypes.ToNodeFromID(edge.To)
		if toNode.Name == "target" {
			if edge.ArgCount == nil || edge.ArgCount.String() != "2" {
				t.Fatalf("target ArgCount = %#v, want 2", edge.ArgCount)
			}
			return
		}
	}
	t.Fatal("expected target call edge")
}

func TestPythonImportedCallRemainsScopedCandidate(t *testing.T) {
	src := []byte(`from os.path import join as p

def run(value):
    return p(value, "child")
`)
	result, err := NewPythonExtractor().Extract("calls.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "join" || target.PkgName != "os.path" {
			continue
		}
		if target.IsResolved {
			t.Fatal("imported Python call must remain unresolved until resolver confirmation")
		}
		if target.FilePath != "calls.py" || target.StartLine != 4 {
			t.Fatalf("target location = %#v, want call-site location", target)
		}
		if edge.Meta[basetypes.MetaImportLocalName] != "p" || edge.Meta[basetypes.MetaImportPath] != "os.path" {
			t.Fatalf("import metadata = %#v", edge.Meta)
		}
		return
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			t.Logf("call target=%s meta=%#v", edge.To, edge.Meta)
		}
	}
	t.Fatal("expected os.path.join candidate call")
}

func TestExtractImportAlias(t *testing.T) {
	src := []byte(`import numpy as np
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "numpy" && fact.LocalName == "np" {
			return
		}
	}
	t.Fatalf("expected numpy alias binding: %#v", result.ImportBindingFacts)
}

func TestPlainImportNode(t *testing.T) {
	src := []byte(`import pandas
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "pandas" && fact.LocalName == "pandas" {
			return
		}
	}
	t.Fatalf("expected pandas binding: %#v", result.ImportBindingFacts)
}

func TestImportAliasBinding(t *testing.T) {
	src := []byte(`from os import path as p
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "os" && fact.ImportedName == "path" && fact.LocalName == "p" {
			return
		}
	}
	t.Fatalf("expected path alias binding: %#v", result.ImportBindingFacts)
}

func TestImportFromMultipleBindings(t *testing.T) {
	src := []byte(`from collections import OrderedDict, defaultdict
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	foundOrderedDict := false
	foundDefaultDict := false
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportedName == "OrderedDict" {
			foundOrderedDict = true
		}
		if fact.ImportedName == "defaultdict" {
			foundDefaultDict = true
		}
	}
	if !foundOrderedDict || !foundDefaultDict {
		t.Fatalf("expected bindings for OrderedDict and defaultdict, got ordered=%v default=%v", foundOrderedDict, foundDefaultDict)
	}
}

func TestImportFromDotted(t *testing.T) {
	src := []byte(`from collections import OrderedDict, defaultdict
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 2 || result.ImportBindingFacts[0].ImportPath != "collections" || result.ImportBindingFacts[1].ImportPath != "collections" {
		t.Fatalf("collections bindings = %#v", result.ImportBindingFacts)
	}
}

func TestRelativeImport(t *testing.T) {
	src := []byte(`from . import utils
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/module.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 {
		t.Fatalf("bindings=%+v", result.ImportBindingFacts)
	}
	want := basetypes.ImportBindingFact{ImportSiteID: basetypes.BuildImportSiteID(basetypes.ImportBindingSourceParserHeuristic, "app/module.py", 1, 6), RawImportPath: ".", ImportPath: "app/utils", LocalName: "utils", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule, LogicalPath: "app/utils", DisplayName: "utils"}, StartLine: 1, StartCol: 6, BindingKind: basetypes.ImportBindingKindPackage, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: basetypes.ModuleLocalProject}
	if !reflect.DeepEqual(result.ImportBindingFacts[0], want) {
		t.Fatalf("binding=%+v want=%+v", result.ImportBindingFacts[0], want)
	}
}

func TestRelativeImportWithModule(t *testing.T) {
	src := []byte(`from .sub import helper
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/module.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "app/sub" && fact.ImportedName == "helper" {
			return
		}
	}
	t.Fatalf("expected relative import binding: %#v", result.ImportBindingFacts)
}

func TestRelativeImportAlias(t *testing.T) {
	src := []byte(`from . import utils as u
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/module.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "app/utils" && fact.LocalName == "u" {
			return
		}
	}
	t.Fatalf("expected relative alias binding: %#v", result.ImportBindingFacts)
}

func TestRelativeImportBindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   basetypes.ImportBindingFact
	}{
		{
			name: "module member", source: "from .sub import helper\n",
			want: basetypes.ImportBindingFact{ImportSiteID: basetypes.BuildImportSiteID(basetypes.ImportBindingSourceParserHeuristic, "app/module.py", 1, 6), RawImportPath: ".sub", ImportPath: "app/sub", LocalName: "helper", ImportedName: "helper", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule, LogicalPath: "app/sub", DisplayName: "sub"}, StartLine: 1, StartCol: 6, BindingKind: basetypes.ImportBindingKindNamed, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: basetypes.ModuleLocalProject},
		},
		{
			name: "aliased submodule", source: "from . import utils as u\n",
			want: basetypes.ImportBindingFact{ImportSiteID: basetypes.BuildImportSiteID(basetypes.ImportBindingSourceParserHeuristic, "app/module.py", 1, 6), RawImportPath: ".", ImportPath: "app/utils", LocalName: "u", UnitHint: basetypes.CodeUnitHint{UnitKind: basetypes.CodeUnitKindModule, LogicalPath: "app/utils", DisplayName: "utils"}, StartLine: 1, StartCol: 6, BindingKind: basetypes.ImportBindingKindPackage, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: basetypes.ModuleLocalProject},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewPythonExtractor().Extract("app/module.py", []byte(tt.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.ImportBindingFacts) != 1 || !reflect.DeepEqual(result.ImportBindingFacts[0], tt.want) {
				t.Fatalf("bindings=%+v want=%+v", result.ImportBindingFacts, tt.want)
			}
		})
	}
}
