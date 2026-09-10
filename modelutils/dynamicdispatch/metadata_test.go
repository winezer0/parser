package dynamicdispatch

import (
	"testing"

	. "github.com/winezer0/parser/basetypes"
)

func TestDynamicCallFactStampRoundTrip(t *testing.T) {
	edge := &Edge{Meta: map[string]any{}}
	StampFact(edge, DynamicCallFact{
		Mechanism: DynamicMechanismReflection, Expression: `value.MethodByName("Run").Call(nil)`,
		Key: "Run", KeyKind: DynamicKeyLiteral, Receiver: "value",
		ReceiverType: TypeEvidence{Name: "Runner", Level: TypeEvidenceInferred},
	})

	fact := FactFromEdge(edge)
	if fact.Mechanism != DynamicMechanismReflection || fact.Key != "Run" || fact.KeyKind != DynamicKeyLiteral {
		t.Fatalf("fact = %+v", fact)
	}
	if fact.Receiver != "value" || fact.ReceiverType.Name != "Runner" || fact.ReceiverType.Level != TypeEvidenceInferred {
		t.Fatalf("receiver evidence = %+v", fact)
	}
	if edge.Origin != OriginSpeculative {
		t.Fatalf("edge metadata = %+v", edge.Meta)
	}
}

func TestDynamicCallFactUnknownKeyDefaultsToUnknown(t *testing.T) {
	edge := &Edge{Meta: map[string]any{MetaDynamicMechanism: string(DynamicMechanismDynamicProperty)}}
	fact := FactFromEdge(edge)
	if fact.KeyKind != DynamicKeyUnknown {
		t.Fatalf("key kind = %q, want unknown", fact.KeyKind)
	}
}

func TestLanguageCapabilitiesCopyIsDetached(t *testing.T) {
	original := LanguageCapabilities{CapabilityDynamicDispatch}
	copy := original.Copy()
	copy[0] = CapabilityTypeInference
	if original[0] != CapabilityDynamicDispatch || !original.Has(CapabilityDynamicDispatch) {
		t.Fatalf("original capabilities changed: %v", original)
	}
}
