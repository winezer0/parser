package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppThisReceiverResolvesDeclaredField checks explicit this member access.
func TestCppThisReceiverResolvesDeclaredField(t *testing.T) {
	const source = `class Box {
public:
    int value;
    int read() { return this->value; }
};
`
	result, err := NewCppExtractor().Extract("this_receiver.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, field := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "read" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindField && node.Name == "value" {
			field = node.ID
		}
	}
	if owner == "" || field == "" {
		t.Fatalf("owner=%q field=%q", owner, field)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 4 {
			if edge.To != field || edge.Meta[basetypes.MetaReceiverType] != "Box" {
				t.Fatalf("this field read=%#v, want field=%q receiver=Box", edge, field)
			}
			return
		}
	}
	t.Fatal("missing this->value read")
}
