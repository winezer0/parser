package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppReorderedCVQualifiersResolveField checks equivalent qualifier order.
func TestCppReorderedCVQualifiersResolveField(t *testing.T) {
	const source = `class Box { public: int value; };
void run() { volatile const Box box{}; int n = box.value; }
`
	result, err := NewCppExtractor().Extract("cv.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	fieldID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing Box.value")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 2 && edge.To == fieldID {
			if edge.Meta[basetypes.MetaReceiverType] != "Box" {
				t.Fatalf("receiver=%v, want Box", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing qualified Box.value read")
}

// TestCppAutoVariableShadowingTypeDoesNotResolveField rejects borrowed type names.
func TestCppAutoVariableShadowingTypeDoesNotResolveField(t *testing.T) {
	const source = `class Box { public: int value; void ping(); };
auto makeUnknown();
void run() { auto Box = makeUnknown(); int n = Box.value; Box.ping(); }
`
	result, err := NewCppExtractor().Extract("shadow-type.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	fieldID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "value" {
			fieldID = node.ID
		}
	}
	if fieldID == "" {
		t.Fatal("missing Box.value declaration")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.Line == 3 && edge.To == fieldID {
			t.Fatalf("dynamic local Box falsely resolved to Box.value: %#v", edge)
		}
		if edge.Kind == basetypes.EdgeCalls && edge.Line == 3 && edge.Meta[basetypes.MetaReceiverType] == "Box" {
			t.Fatalf("dynamic local Box falsely resolved to Box method: %#v", edge)
		}
	}
}
