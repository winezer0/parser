package typescript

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
		{name: "relative", path: "./user", want: basetypes.ModuleLocalProject},
		{name: "third_party", path: "react", want: basetypes.ModuleDependency},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tsImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTypeScriptImportSourceFromParserContext(t *testing.T) {
	src := []byte(`import { User } from "@app/user";
const value = User;
`)
	pc := &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			WorkspacePkgs: map[string]bool{"src/app": true},
			PathAliases:   map[string]string{"@app": "src/app"},
		},
	}
	result, err := NewTypeScriptExtractor().Run("app.ts", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ImportPath != "src/app/user" || result.ImportBindingFacts[0].ModuleClass != basetypes.ModuleLocalProject {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}
