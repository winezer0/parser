package imports

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestClassifyImportModule(t *testing.T) {
	parserContext := &basetypes.ParserContext{Module: &basetypes.ModuleContext{
		WorkspacePkgs: map[string]bool{"example.com/app/pkg": true},
		Dependencies:  map[string]string{"github.com/acme/lib": "v1.0.0"},
	}}
	tests := []struct {
		name       string
		language   string
		importPath string
		want       basetypes.ModuleClass
	}{
		{name: "Go standard library", language: basetypes.LanguageGo, importPath: "os/exec", want: basetypes.ModuleStandardLibrary},
		{name: "Go standard library root", language: basetypes.LanguageGo, importPath: "context", want: basetypes.ModuleStandardLibrary},
		{name: "Go workspace package", language: basetypes.LanguageGo, importPath: "example.com/app/pkg", want: basetypes.ModuleLocalProject},
		{name: "declared dependency", language: basetypes.LanguageGo, importPath: "github.com/acme/lib", want: basetypes.ModuleDependency},
		{name: "undeclared Go dependency", language: basetypes.LanguageGo, importPath: "example.net/lib/pkg", want: basetypes.ModuleDependency},
		{name: "unknown local-looking path", language: basetypes.LanguageGo, importPath: "internal/pkg", want: basetypes.ModuleUnknown},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ClassifyImportModule(parserContext, test.language, test.importPath); got != test.want {
				t.Fatalf("ClassifyImportModule() = %d, want %d", got, test.want)
			}
		})
	}
}
