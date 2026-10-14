package java

import (
	"context"
	"testing"

	"github.com/winezer0/parser/tsitter"
	javaGrammar "github.com/winezer0/parser/tsitter/java"
)

// TestJavaFieldStreamIncludesNestedSelectors preserves each field hop.
func TestJavaFieldStreamIncludesNestedSelectors(t *testing.T) {
	const source = `class Use { void run(Holder h) { int value = h.box.x; } }`
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(javaGrammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	accesses := javaFieldAccessStream(tree.RootNode(), []byte(source), nil)
	want := map[string]bool{"h.box": false, "h.box.x": false}
	for _, access := range accesses {
		if access.faNode == nil {
			t.Fatal("missing selector AST")
		}
		text := access.faNode.Content([]byte(source))
		if _, ok := want[text]; ok {
			want[text] = true
		}
	}
	if len(accesses) != 2 || !want["h.box"] || !want["h.box.x"] {
		t.Fatalf("field hops=%v, want h.box and h.box.x", accesses)
	}
}
