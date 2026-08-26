package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoReflectionCallEmitsDynamicFact(t *testing.T) {
	src := []byte(`package demo

import "reflect"

func invoke(value reflect.Value) {
	value.MethodByName("Run").Call()
}
`)
	result, err := NewGoExtractor().Extract("invoke.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismReflection) {
			found = edge
			break
		}
	}
	if found == nil {
		for _, edge := range result.Edges {
			t.Logf("edge from=%s to=%s kind=%s meta=%v", edge.From, edge.To, edge.Kind, edge.Meta)
		}
		t.Fatalf("dynamic reflection edge not found")
	}
	fact := basetypes.DynamicCallFactFromEdge(found)
	if fact.Key != "Run" || fact.KeyKind != basetypes.DynamicKeyLiteral || fact.Mechanism != basetypes.DynamicMechanismReflection {
		t.Fatalf("dynamic fact = %+v", fact)
	}
	if !basetypes.IsUnresolvedTarget(found.To) || found.Origin != basetypes.OriginSpeculative {
		t.Fatalf("dynamic edge = %+v", found)
	}
}
