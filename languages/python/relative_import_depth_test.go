package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonRelativeImportsPreserveDepthAndWildcard checks multi-level bindings.
func TestPythonRelativeImportsPreserveDepthAndWildcard(t *testing.T) {
	cases := []struct{ name, source, path, local, imported, kind string }{
		{"alias", "from ..shared import thing as alias\n", "app/shared", "alias", "thing", basetypes.ImportBindingKindNamed},
		{"wildcard", "from ..shared import *\n", "app/shared", "", "*", basetypes.ImportBindingKindWildcard},
		{"same package submodule", "from . import child\n", "app/feature/child", "child", "", basetypes.ImportBindingKindPackage},
		{"aliased submodule", "from . import child as alias\n", "app/feature/child", "alias", "", basetypes.ImportBindingKindPackage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPythonExtractor().Extract("app/feature/module.py", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.ImportBindingFacts) != 1 {
				t.Fatalf("bindings=%+v", result.ImportBindingFacts)
			}
			got := result.ImportBindingFacts[0]
			if got.ImportPath != tc.path || got.LocalName != tc.local || got.ImportedName != tc.imported || got.BindingKind != tc.kind {
				t.Errorf("binding=%+v", got)
			}
		})
	}
}

// TestPythonAbsoluteWildcardImportKeepsBindingKind checks wildcard evidence.
func TestPythonAbsoluteWildcardImportKeepsBindingKind(t *testing.T) {
	result, err := NewPythonExtractor().Extract("module.py", []byte("from math import *\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 {
		t.Fatalf("bindings=%+v", result.ImportBindingFacts)
	}
	got := result.ImportBindingFacts[0]
	if got.ImportPath != "math" || got.ImportedName != "*" || got.BindingKind != basetypes.ImportBindingKindWildcard {
		t.Errorf("wildcard=%+v", got)
	}
}

// TestPythonRelativeImportOutsidePackageStaysUnbound checks excessive parent traversal.
func TestPythonRelativeImportOutsidePackageStaysUnbound(t *testing.T) {
	result, err := NewPythonExtractor().Extract("app/module.py", []byte("from ....shared import item\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 0 {
		t.Errorf("out-of-root bindings=%+v", result.ImportBindingFacts)
	}
}

// TestPythonRootRelativeImportKeepsModuleStem checks module-root imports.
func TestPythonRootRelativeImportKeepsModuleStem(t *testing.T) {
	result, err := NewPythonExtractor().Extract("module.py", []byte("from .shared import item\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "shared" {
		t.Errorf("root-relative bindings=%+v", result.ImportBindingFacts)
	}
}
