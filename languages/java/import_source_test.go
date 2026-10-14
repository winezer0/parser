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

func TestJavaStaticImportBindingIsConsumedByBareCall(t *testing.T) {
	src := []byte(`package demo;
import static com.example.Utility.run;
class App {
    void invoke() { run(); }
}
`)
	result, err := NewJavaExtractor().Extract("App.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ImportBindingFacts) != 1 {
		t.Fatalf("static import facts = %#v", result.ImportBindingFacts)
	}
	fact := result.ImportBindingFacts[0]
	if fact.BindingKind != basetypes.ImportBindingKindStaticMember || fact.LocalName != "run" || fact.ImportPath != "com/example/Utility/run" {
		t.Fatalf("static import fact = %#v", fact)
	}
	var callerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "invoke" {
			callerID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == callerID && edge.Line == 4 && basetypes.ToNodeFromID(edge.To).Method == "run" {
			return
		}
	}
	t.Fatal("static-imported bare call was not emitted from invoke")
}
