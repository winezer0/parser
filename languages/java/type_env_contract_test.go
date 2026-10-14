package java

import (
	"context"
	"testing"

	"github.com/winezer0/parser/tsitter"
	javaGrammar "github.com/winezer0/parser/tsitter/java"
)

// TestJavaTypeEnvInfersOnlyDirectConstructors checks the file-level inference boundary.
func TestJavaTypeEnvInfersOnlyDirectConstructors(t *testing.T) {
	src := []byte(`class Use { void run() { var target = factory(new Worker()); var direct = new Worker(); } }`)
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(javaGrammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	var vars []javaDeferredVar
	walkJavaNodes(tree.RootNode(), func(node *tsitter.Node) bool {
		if node.Type() != "local_variable_declaration" {
			return true
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			decl := node.NamedChild(i)
			if decl == nil || decl.Type() != "variable_declarator" {
				continue
			}
			name := decl.ChildByFieldName("name")
			if name != nil {
				vars = append(vars, javaDeferredVar{name: name.Content(src), isLocal: true, defNode: node})
			}
		}
		return true
	})
	if len(vars) != 2 {
		t.Fatalf("local declarations=%d, want 2", len(vars))
	}
	tenv := buildJavaTypeEnv(vars, src)
	if _, found := tenv["target"]; found {
		t.Errorf("nested new assigned target type %q", tenv["target"])
	}
	if tenv["direct"] != "Worker" {
		t.Errorf("direct constructor type=%q, want Worker", tenv["direct"])
	}
}
