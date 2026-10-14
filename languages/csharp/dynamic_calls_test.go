package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestCSharpReflectionCallEmitsDynamicFact(t *testing.T) {
	src := []byte(`using System;
class Demo {
  void InvokeIt(Type type, object value) {
    type.GetMethod("Run").Invoke(value, null);
  }
}`)
	result, err := NewCSharpExtractor().Extract("Demo.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "Run" || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatalf("dynamic reflection edge not found")
}

func TestCSharpReflectionNameofEmitsConstantDynamicFact(t *testing.T) {
	src := []byte(`using System;
class Demo {
  void Run() {}
  void InvokeIt(Type type, object value) {
    type.GetMethod(nameof(Run)).Invoke(value, null);
  }
}`)
	result, err := NewCSharpExtractor().Extract("Demo.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "Run" || fact.KeyKind != basetypes.DynamicKeyConstant || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatal("missing nameof reflection dynamic fact")
}

func TestCSharpReflectionKeyRejectsNonConstantNameof(t *testing.T) {
	for _, expression := range []string{
		"type.GetMethod(nameof()).Invoke(value)",
		"type.GetMethod(nameof(Run + suffix)).Invoke(value)",
		"type.GetMethod(nameof(Service.9Run)).Invoke(value)",
	} {
		if key, _, ok := csharpReflectionKey(expression); ok || key != "" {
			t.Errorf("reflection key for %q = %q, want no static key", expression, key)
		}
	}
}
