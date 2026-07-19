package php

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
		{name: "relative", path: "./vendor/autoload.php", want: basetypes.SourceLocal},
		{name: "absolute", path: "/app/Controller.php", want: basetypes.SourceLocal},
		{name: "unknown", path: "vendor/autoload.php", want: basetypes.SourceImport},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := phpIncludeSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPHPImportSourceFromParserContext(t *testing.T) {
	src := []byte(`<?php
use App\Service\Foo;
`)
	pc := &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			WorkspacePkgs: map[string]bool{"App\\Service": true},
		},
	}
	result, err := NewPHPExtractor().RunWithContext("app.php", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		if edge.Source != basetypes.SourceLocal {
			t.Fatalf("import edge Source = %q, want %q", edge.Source, basetypes.SourceLocal)
		}
		foundImportNode := false
		for _, node := range result.Nodes {
			if node.Kind != basetypes.KindImport {
				continue
			}
			foundImportNode = true
			if node.Meta[basetypes.MetaSource] != basetypes.SourceLocal {
				t.Fatalf("import node MetaSource = %v, want %q", node.Meta[basetypes.MetaSource], basetypes.SourceLocal)
			}
		}
		if !foundImportNode {
			t.Fatal("expected import node not found")
		}
		return
	}
	t.Fatal("expected import edge not found")
}
