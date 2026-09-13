package php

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
		{name: "relative", path: "./vendor/autoload.php", want: basetypes.ModuleLocalProject},
		{name: "absolute", path: "/app/Controller.php", want: basetypes.ModuleLocalProject},
		{name: "unknown", path: "vendor/autoload.php", want: basetypes.ModuleUnknown},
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
	result, err := NewPHPExtractor().Run("app.php", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ModuleClass != basetypes.ModuleLocalProject {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}
