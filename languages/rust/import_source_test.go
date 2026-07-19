package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestImportSourceClassification(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "crate", path: "crate::mod::Thing", want: basetypes.SourceLocal},
		{name: "std", path: "std::io", want: basetypes.SourceStd},
		{name: "unknown", path: "serde::Deserialize", want: basetypes.SourceImport},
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
	result, err := NewRustExtractor().RunWithContext("main.rs", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		if edge.Source != basetypes.SourceDep {
			t.Fatalf("import edge Source = %q, want %q", edge.Source, basetypes.SourceDep)
		}
		foundImportNode := false
		for _, node := range result.Nodes {
			if node.Kind != basetypes.KindImport {
				continue
			}
			foundImportNode = true
			if node.Meta[basetypes.MetaSource] != basetypes.SourceDep {
				t.Fatalf("import node MetaSource = %v, want %q", node.Meta[basetypes.MetaSource], basetypes.SourceDep)
			}
		}
		if !foundImportNode {
			t.Fatal("expected import node not found")
		}
		return
	}
	t.Fatal("expected import edge not found")
}
