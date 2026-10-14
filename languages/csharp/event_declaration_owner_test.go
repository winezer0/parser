package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpEventDeclarationDoesNotEmitFromSameLineMethod checks declaration semantics.
func TestCSharpEventDeclarationDoesNotEmitFromSameLineMethod(t *testing.T) {
	const source = `using System; class Publisher { public event EventHandler Changed; void Subscribe() {} }
`
	result, err := NewCSharpExtractor().Extract("same-line-event.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var eventID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "Changed" && node.Meta[basetypes.MetaIsEvent] == true {
			eventID = node.ID
		}
	}
	if eventID == "" {
		t.Fatal("missing Changed event field")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeEmits && edge.To == eventID {
			t.Fatalf("event declaration produced an emission edge: %#v", edge)
		}
	}
}
