package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestJavaReflectionCallEmitsDynamicFact(t *testing.T) {
	src := []byte(`class Demo {
  void invoke(Class<?> type, Object value) {
    type.getMethod("run").invoke(value);
  }
}`)
	result, err := NewJavaExtractor().Extract("Demo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "run" || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatalf("dynamic reflection edge not found")
}

func TestJavaReflectionCallWithVariableArgumentsEmitsNestedFacts(t *testing.T) {
	src := []byte(`class Demo {
  void invoke(Class<?> type, String className, String methodName, Object value) {
    Class<?> target = Class.forName(className);
    target.getMethod(methodName, String.class).invoke(target.getMethod(methodName).invoke(null), value);
  }
}`)
	result, err := NewJavaExtractor().Extract("Demo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismReflection) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		if fact.Key != "methodName" || fact.KeyKind != basetypes.DynamicKeyConstant || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		count++
	}
	if count != 2 {
		t.Fatalf("dynamic reflection edge count = %d, want 2", count)
	}
}

func TestJavaReflectionTypeLookupEmitsDynamicTypeBoundary(t *testing.T) {
	src := []byte(`class Demo {
  void load(String className) {
    Class<?> target = Class.forName(className);
  }
}`)
	result, err := NewJavaExtractor().Extract("Demo.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaDynamicMechanism] != string(basetypes.DynamicMechanismTypeLookup) {
			continue
		}
		fact := dynamicdispatch.FactFromEdge(edge)
		toNode := basetypes.ToNodeFromID(edge.To)
		if fact.Key != "className" || fact.KeyKind != basetypes.DynamicKeyConstant || toNode.NodeKind != basetypes.KindType || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic type lookup = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatal("dynamic type lookup edge not found")
}
