package typescript

import "testing"

// TestTSHandlerGrammarAndLifecycle checks both grammars and query cleanup.
func TestTSHandlerGrammarAndLifecycle(t *testing.T) {
	h := NewTSHandler()
	if h.Language() != "typescript" {
		t.Fatalf("language=%q", h.Language())
	}
	want := map[string]bool{".ts": false, ".tsx": false, ".mts": false, ".cts": false}
	for _, ext := range h.Extensions() {
		if _, ok := want[ext]; !ok {
			t.Fatalf("unexpected extension %q", ext)
		}
		want[ext] = true
	}
	for ext, found := range want {
		if !found {
			t.Errorf("missing extension %s", ext)
		}
	}
	if h.GrammarFor("view.TSX") == nil || h.GrammarFor("view.ts") == nil || h.Grammar() == nil {
		t.Fatal("missing TSX or TypeScript grammar")
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	var empty *TSHandler
	if err := empty.Close(); err != nil {
		t.Fatal(err)
	}
}
