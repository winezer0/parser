package java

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
		{name: "stdlib", path: "java.util.List", want: basetypes.ModuleStandardLibrary},
		{name: "javax_stdlib", path: "javax.servlet.http.HttpServlet", want: basetypes.ModuleStandardLibrary},
		{name: "unknown", path: "com.example.Foo", want: basetypes.ModuleUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := javaImportSource(tt.path); got != tt.want {
				t.Fatalf("source mismatch: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestJavaImportSourceFromParserContext(t *testing.T) {
	src := []byte(`package demo;
import com.example.Foo;
class App {}
`)
	pc := &basetypes.ParserContext{
		Module: &basetypes.ModuleContext{
			WorkspacePkgs: map[string]bool{"com.example": true},
		},
	}
	result, err := NewJavaExtractor().Run("App.java", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 || result.ImportBindingFacts[0].ModuleClass != basetypes.ModuleLocalProject {
		t.Fatalf("import bindings = %#v", result.ImportBindingFacts)
	}
}
