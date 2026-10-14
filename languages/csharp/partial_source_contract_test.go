package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCSharpPartialSourceRetainsCompletedDeclarations keeps usable facts before incomplete editor input.
func TestCSharpPartialSourceRetainsCompletedDeclarations(t *testing.T) {
	for _, tail := range []string{
		"class", "class Incomplete { void Missing(", "record Entry(", "namespace", "using",
		"class Extra { public int[] Values; public object Run(){return;}}",
		"struct Container<T> { private protected int Value; protected internal void Run(){} }",
		"interface IContract<T> { T Get(); }", "enum State { First, Second }", "record Entry<T>(T Value);",
		"class Extra { void Run(){ var a=new { Name=1 }; var b=new[] {1,2}; var c=(1,2); } }",
		"class Extra { void Run(){ object item; item=null; item=true; item=1.5; item='a'; } }",
	} {
		t.Run(tail, func(t *testing.T) {
			for _, options := range []pipeline.ExtractOptions{pipeline.DefaultExtractOptions(), pipeline.FullValueFlowOptions()} {
				result, err := NewCSharpExtractorWithOptions(options).Extract("partial.cs", []byte("class Complete { public int Keep(){return 1;} }\n"+tail), nil)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, node := range result.Nodes {
					if node.Kind == basetypes.KindMethod && node.Name == "Keep" && node.StartLine == 1 {
						found = true
					}
				}
				if !found {
					t.Fatal("completed method lost")
				}
			}
		})
	}
}

// TestCSharpHandlerLifecycle verifies advertised extensions and safe repeated query release.
func TestCSharpHandlerLifecycle(t *testing.T) {
	h := NewCSharpHandler()
	if h.Language() != basetypes.LanguageCSharp || len(h.Extensions()) != 1 || h.Extensions()[0] != ".cs" || h.Grammar() == nil {
		t.Fatal("invalid handler contract")
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	var empty *CSharpHandler
	if err := empty.Close(); err != nil {
		t.Fatal(err)
	}
}
