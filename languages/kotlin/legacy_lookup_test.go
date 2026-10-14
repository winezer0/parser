package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestKotlinLookupWithoutFileIndex keeps staged extraction lookup compatible.
func TestKotlinLookupWithoutFileIndex(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "owner", Kind: basetypes.KindMethod, Name: "read", Meta: map[string]any{basetypes.MetaReceiver: "Box"}},
		{ID: "field", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "Box", basetypes.MetaFieldType: "Int"}},
		{ID: "other", Kind: basetypes.KindField, Name: "value", Meta: map[string]any{basetypes.MetaReceiver: "Other", basetypes.MetaFieldType: "String"}},
		{ID: "box", Kind: basetypes.KindType, Name: "Box", FilePath: "Box.kt"},
	}}
	h := NewKtHandler()
	if extensions := h.Extensions(); len(extensions) != 2 || extensions[0] != ".kt" || extensions[1] != ".kts" {
		t.Fatalf("Kotlin extensions = %#v", extensions)
	}
	defer func() {
		if err := h.Close(); err != nil {
			t.Fatal(err)
		}
	}()
	if got := h.findKotlinOwnerReceiver(result, "owner"); got != "Box" {
		t.Fatalf("owner receiver = %q", got)
	}
	if got := h.findKotlinOwnerReceiver(result, "missing"); got != "" {
		t.Fatalf("missing owner receiver = %q", got)
	}
	fields := h.buildKotlinFieldIndex(result)
	if got := fields["Box::value"]; got.id != "field" || got.fieldType != "Int" {
		t.Fatalf("Box field = %#v", got)
	}
	if got := fields["Other::value"]; got.id != "other" || got.fieldType != "String" {
		t.Fatalf("Other field = %#v", got)
	}
	walker := ktFlowWalker{em: &tsemitter.NodeEmitter{Result: result}, filePath: "Box.kt"}
	if !walker.isCurrentFileKotlinType("Box") || walker.isCurrentFileKotlinType("Other") {
		t.Fatal("current-file type lookup crossed receiver or file boundary")
	}
}
