package python

import (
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
		if edge.Meta[basetypes.MetaImportLocalName] != "p" || edge.Meta[basetypes.MetaImportedName] != "join" || edge.Meta[basetypes.MetaImportPath] != "os.path" {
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
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeImports && e.Alias == "np" {
			return
		}
	}
	t.Fatal("expected import node for numpy as np not found")
}

func TestPlainImportNode(t *testing.T) {
	src := []byte(`import pandas
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range result.Nodes {
		if n.Kind != basetypes.KindImport {
			continue
		}
		if n.Name == "pandas" && n.Meta[basetypes.MetaPath] == "pandas" {
			return
		}
	}
	t.Fatal("expected import node for pandas not found")
}

func TestImportAliasBinding(t *testing.T) {
	src := []byte(`from os import path as p
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ToNodeFromID(e.To)
		if toNode.Name == "path" && toNode.ImportType == basetypes.ImportTypeModule {
			if e.Meta[basetypes.MetaImportedName] != "path" || e.Meta[basetypes.MetaImportPath] != "os" {
				t.Fatalf("unexpected alias binding meta: %#v", e.Meta)
			}
			return
		}
	}
	t.Fatal("expected binding import edge for path as p not found")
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
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ToNodeFromID(e.To)
		if toNode.Name == "OrderedDict" && toNode.ImportType == basetypes.ImportTypeModule {
			foundOrderedDict = true
		}
		if toNode.Name == "defaultdict" && toNode.ImportType == basetypes.ImportTypeModule {
			foundDefaultDict = true
		}
	}
	if !foundOrderedDict || !foundDefaultDict {
		t.Fatalf("expected import edges for OrderedDict and defaultdict, got ordered=%v default=%v", foundOrderedDict, foundDefaultDict)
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
	var importNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindImport && n.Name == "collections" {
			importNode = n
			break
		}
	}
	if importNode == nil {
		t.Fatal("expected import node 'collections' not found")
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
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ToNodeFromID(e.To)
		if toNode.PkgName == "app/utils" && toNode.ImportType == basetypes.ImportTypeModule {
			return
		}
	}
	t.Fatal("expected relative import edge not found")
}

func TestRelativeImportWithModule(t *testing.T) {
	src := []byte(`from .sub import helper
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/module.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ToNodeFromID(e.To)
		if toNode.PkgName == "app/sub" && toNode.ImportType == basetypes.ImportTypeModule {
			return
		}
	}
	t.Fatal("expected relative import edge not found")
}

func TestRelativeImportAlias(t *testing.T) {
	src := []byte(`from . import utils as u
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("app/module.py", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ToNodeFromID(e.To)
		if toNode.PkgName == "app/utils" && toNode.Name == "utils" && e.Alias == "u" {
			return
		}
	}
	t.Fatal("expected relative aliased import edge not found")
}
