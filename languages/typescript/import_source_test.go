package typescript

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
		{name: "relative", path: "./user", want: basetypes.SourceLocal},
		{name: "third_party", path: "react", want: basetypes.SourceDep},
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
	result, err := NewTypeScriptExtractor().RunWithContext("app.ts", src, pc)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeImports {
			continue
		}
		toNode := basetypes.ParseToNode(edge.To)
		if edge.Source != basetypes.SourceLocal || toNode.PkgName != "src/app/user" {
			t.Fatalf("import edge = (%q, %q), want (%q, %q)", edge.Source, toNode.PkgName, basetypes.SourceLocal, "src/app/user")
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
