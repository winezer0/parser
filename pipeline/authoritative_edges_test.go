package pipeline_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/languages/kotlin"
	parserpipeline "github.com/winezer0/parser/pipeline"
)

// TestAuthoritativeEdgeMatrix protects the parser facts used by downstream resolvers.
func TestAuthoritativeEdgeMatrix(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		source  []byte
		newPipe func() *parserpipeline.ExtractPipeline
		kinds   []basetypes.EdgeKind
	}{
		{
			name:    "defines",
			file:    "main.go",
			source:  []byte("package sample\n\ntype Service struct{}\n\nfunc Handle() {}\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return golang.NewGoExtractor() },
			kinds:   []basetypes.EdgeKind{basetypes.EdgeDefines},
		},
		{
			name:    "emits-and-provides",
			file:    "Application.kt",
			source:  []byte("import io.ktor.server.routing.*\n\nfun Application.module() {\n    get(\"/users\", ::listUsers)\n}\n\nfun listUsers() {}\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() },
			kinds:   []basetypes.EdgeKind{basetypes.EdgeEmits, basetypes.EdgeProvides},
		},
		{
			name:    "extends-and-implements",
			file:    "types.cs",
			source:  []byte("interface IRunnable { void Run(); }\nclass Base {}\nclass Derived : Base, IRunnable { public void Run() {} }\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return csharp.NewCSharpExtractor() },
			kinds:   []basetypes.EdgeKind{basetypes.EdgeExtends, basetypes.EdgeImplements},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.newPipe().Extract(tc.file, tc.source, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, kind := range tc.kinds {
				if got := countEdges(result, kind); got == 0 {
					t.Fatalf("missing authoritative %s edge; edges=%#v", kind, result.Edges)
				}
			}
		})
	}
}
