package pipeline_test

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/modelutils/lexical"
)

// TestRustPersistedLexicalContract checks declaration identity independently from graph digests.
func TestRustPersistedLexicalContract(t *testing.T) {
	result, err := rust.NewRustExtractor().Extract("main.rs", []byte("fn main() { let value = 1; value; }\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.LexicalIndex == nil || result.LexicalSnapshot == nil || !result.LexicalSnapshot.Complete {
		t.Fatal("missing complete Rust facts")
	}
	at := basetypes.LexicalPosition{Line: 1, Column: 27}
	selected := result.LexicalIndex.Lookup("value", at)
	if selected.State != basetypes.LexicalBound || selected.Binding.Declaration != (basetypes.LexicalPosition{Line: 1, Column: 17}) {
		t.Fatalf("selected declaration = %+v", selected)
	}
	files := 0
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFile {
			continue
		}
		files++
		decoded, err := lexical.Decode(node)
		if err != nil || decoded == nil {
			t.Fatalf("missing persisted query: %v", err)
		}
		if got := decoded.Lookup("value", at); !reflect.DeepEqual(got, selected) {
			t.Fatalf("round trip = %+v", got)
		}
		if got := decoded.LookupNamespace("value", basetypes.LexicalNamespaceMacro, at); got.State != basetypes.LexicalAbsent {
			t.Fatalf("value occupied macro namespace: %+v", got)
		}
	}
	if files != 1 {
		t.Fatalf("file facts = %d, want 1", files)
	}
}
