package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPCompositeSignaturePreservesConstituents checks union and intersection evidence.
func TestPHPCompositeSignaturePreservesConstituents(t *testing.T) {
	const source = `<?php
interface A {}
interface B {}
function combine(A|B $value): A&B { return $value; }
`
	result, err := NewPHPExtractor().Extract("composite_type.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var paramID, functionID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "value" {
			paramID = node.ID
			if node.Meta[basetypes.MetaDeclaredType] != "A|B" || node.Meta[basetypes.MetaTypeAnnotationState] != string(basetypes.TypeAnnotationComposite) {
				t.Errorf("parameter type metadata=%#v", node.Meta)
			}
		}
		if node.Kind == basetypes.KindFunction && node.Name == "combine" {
			functionID = node.ID
		}
	}
	if paramID == "" || functionID == "" {
		t.Fatalf("missing signature nodes: %q %q", paramID, functionID)
	}
	want := map[string]map[string]bool{paramID: {"A": false, "B": false}, functionID: {"A": false, "B": false}}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeTypedAs && edge.From == paramID || edge.Kind == basetypes.EdgeReturns && edge.From == functionID {
			t.Errorf("composite type became a single target: %#v", edge)
		}
		if edge.Kind != basetypes.EdgeReferences {
			continue
		}
		if names, ok := want[edge.From]; ok {
			target := basetypes.ToNodeFromID(edge.To)
			if _, ok := names[target.Name]; ok {
				names[target.Name] = true
			}
		}
	}
	for owner, names := range want {
		for name, found := range names {
			if !found {
				t.Errorf("missing %s reference from %s", name, owner)
			}
		}
	}
}
