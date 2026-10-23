package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpNamespaceCatalogEvidence preserves unknown occupancy while proving only exact catalog imports.
func TestCSharpNamespaceCatalogEvidence(t *testing.T) {
	for _, tc := range []struct{ name, source, path string }{
		{"namespace catalog", `using System.Diagnostics;class User{void Run(string cmd){Process.Start(cmd);}}`, "System.Diagnostics"},
		{"local shadow", `using System.Diagnostics;class User{void Run(dynamic Process,string cmd){Process.Start(cmd);}}`, ""},
		{"source type", `using System.Diagnostics;class Process{public static void Start(string cmd){}}class User{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"other namespace", `using System.Diagnostics;using Remote;class User{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"other alias", `using System.Diagnostics;using Other=Remote.Other;class User{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"static using", `using System.Diagnostics;using static System.Math;class User{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"global using", `global using System.Diagnostics;class User{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"generic shadow", `using System.Diagnostics;class User{void Run<Process>(string cmd){Process.Start(cmd);}}`, ""},
		{"inheritance boundary", `using System.Diagnostics;class User:Base{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"missing catalog", `using Remote;class User{void Run(string cmd){Process.Start(cmd);}}`, ""},
		{"sibling import", `namespace A{using Remote;class Other{}}namespace B{using System.Diagnostics;class User{void Run(string cmd){Process.Start(cmd);}}}`, "System.Diagnostics"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCSharpExtractor().Extract("catalog.cs", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				found = true
				path, _ := edge.Meta[basetypes.MetaImportPath].(string)
				if path != tc.path {
					t.Fatalf("catalog path=%q want=%q; meta=%v", path, tc.path, edge.Meta)
				}
				if tc.path != "" && edge.Meta[basetypes.MetaLexicalState] != basetypes.LexicalUnknown {
					t.Fatalf("catalog proof replaced lexical occupancy: %v", edge.Meta)
				}
			}
			if !found {
				t.Fatal("call relationship missing")
			}
		})
	}
}

// TestCSharpNamespaceCatalogRequiresAuthority rejects a detached or missing lexical query.
func TestCSharpNamespaceCatalogRequiresAuthority(t *testing.T) {
	node, src := csharpContractSyntax(t, `class User{void Run(){Process.Start("cmd");}}`, "invocation_expression")
	function := node.ChildByFieldName("function")
	site, _ := csharpCallMemberParts(function)
	call := csharpDeferredCall{isMember: true, name: "Start", receiver: "Process", node: node}
	for _, result := range []*basetypes.ExtractionResult{nil, {}, {LexicalSnapshot: &basetypes.LexicalSnapshot{Complete: true}}} {
		context := csharpExpressionContext{src: src, result: result}
		if context.catalogReceiver(call, site) != "" {
			t.Fatal("missing authoritative query proved a catalog receiver")
		}
	}
}
