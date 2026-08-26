package basetypes

import "testing"

func TestMeasureDynamicDispatch(t *testing.T) {
	edges := []*Edge{
		{Kind: EdgeCalls, Meta: map[string]any{MetaDynamicMechanism: string(DynamicMechanismReflection), MetaDynamicKeyKind: string(DynamicKeyLiteral)}},
		{Kind: EdgeCalls, Meta: map[string]any{MetaDynamicMechanism: string(DynamicMechanismDynamicProperty), MetaDynamicKeyKind: string(DynamicKeyUnknown)}},
		{Kind: EdgeCalls},
	}
	got := MeasureDynamicDispatch(edges)
	if got.EdgeCount != 3 || got.DynamicEdgeCount != 2 || got.UnknownKeyCount != 1 {
		t.Fatalf("metrics = %+v", got)
	}
	if got.ByMechanism[string(DynamicMechanismReflection)] != 1 || got.ByKeyKind[string(DynamicKeyUnknown)] != 1 {
		t.Fatalf("metric dimensions = %+v", got)
	}
}

func TestIsDynamicCallEdge(t *testing.T) {
	edges := []*Edge{
		{Kind: EdgeCalls, Meta: map[string]any{MetaDynamicMechanism: string(DynamicMechanismReflection)}},
		{Kind: EdgeCalls, Meta: map[string]any{MetaDynShape: "subscript"}},
		{Kind: EdgeCalls},
		{Kind: EdgeReferences, Meta: map[string]any{MetaDynamicMechanism: string(DynamicMechanismReflection)}},
	}
	for index, edge := range edges {
		want := index < 2
		if got := IsDynamicCallEdge(edge); got != want {
			t.Fatalf("edge %d dynamic = %v, want %v", index, got, want)
		}
	}
}
