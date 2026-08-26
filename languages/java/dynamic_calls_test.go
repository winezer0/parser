package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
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
		fact := basetypes.DynamicCallFactFromEdge(edge)
		if fact.Key != "run" || !basetypes.IsUnresolvedTarget(edge.To) {
			t.Fatalf("dynamic fact = %+v, edge = %+v", fact, edge)
		}
		return
	}
	t.Fatalf("dynamic reflection edge not found")
}
