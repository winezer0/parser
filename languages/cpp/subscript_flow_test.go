package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppSubscriptDoesNotAliasNamedField checks operator indexing semantics.
func TestCppSubscriptDoesNotAliasNamedField(t *testing.T) {
	const source = `class Box { public: int value; int operator[](const char* key) { return 0; } };
void sink(int input) {}
void run(Box box) { sink(box["value"]); }
`
	result, err := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("subscript.cpp", []byte(source), nil)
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
		t.Fatal("missing value field")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 3 && edge.From == fieldID {
			t.Fatalf("operator[] falsely read Box.value: %#v", edge)
		}
	}
}
