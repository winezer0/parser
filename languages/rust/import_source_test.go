package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestImportSourceClassification(t *testing.T) {
	tests := []struct {
		name string
		path string
		want basetypes.ModuleClass
	}{
		{name: "crate", path: "crate::mod::Thing", want: basetypes.ModuleLocalProject},
		{name: "std", path: "std::io", want: basetypes.ModuleStandardLibrary},
		{name: "unknown", path: "serde::Deserialize", want: basetypes.ModuleUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rustImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRustImportSourceFromParserContext(t *testing.T) {
	src := []byte(`use serde::Deserialize;
fn main() {}
`)
	pc := &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			Dependencies: map[string]string{"serde": "1.0.0"},
		},
	}
	result, err := NewRustExtractor().Run("main.rs", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		if edge.TargetModuleClass != basetypes.ModuleDependency {
			t.Fatalf("import edge Source = %q, want %q", edge.TargetModuleClass, basetypes.ModuleDependency)
		}
		foundImportNode := false
		for _, node := range result.Nodes {
			if node.Kind != basetypes.KindImport {
				continue
			}
			foundImportNode = true
			if node.ModuleClass != basetypes.ModuleDependency {
				t.Fatalf("import node Source = %v, want %q", node.ModuleClass, basetypes.ModuleDependency)
			}
		}
		if !foundImportNode {
			t.Fatal("expected import node not found")
		}
		return
	}
	t.Fatal("expected import edge not found")
}

func TestRustGroupedAndWildcardImportsProduceStructuredBindings(t *testing.T) {
	src := []byte(`use std::{io::Read, fs::File};
use serde::*;
fn main() {}
`)
	result, err := NewRustExtractor().Run("main.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, fact := range result.ImportBindingFacts {
		seen[fact.ImportPath+"/"+fact.ImportedName] = true
	}
	for _, key := range []string{"std::io/Read", "std::fs/File", "serde/*"} {
		if !seen[key] {
			t.Fatalf("missing structured Rust import %q: %#v", key, result.ImportBindingFacts)
		}
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportedName == "*" && fact.BindingKind != basetypes.ImportBindingKindWildcard {
			t.Fatalf("wildcard binding kind = %#v", fact)
		}
	}
}
