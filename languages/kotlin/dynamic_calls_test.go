package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

func TestKotlinReflectionCallEmitsDynamicFact(t *testing.T) {
	result, err := NewKotlinExtractor().Extract("reflect.kt", []byte(`class Runner { fun run() {} }
fun invoke(value: Any, target: Any) { value.javaClass.getDeclaredMethod("run").invoke(target) }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismReflection) {
			fact := dynamicdispatch.FactFromEdge(edge)
			if fact.Key != "run" || fact.KeyKind != basetypes.DynamicKeyLiteral {
				t.Fatalf("dynamic fact = %#v", fact)
			}
			return
		}
	}
	t.Fatal("missing Kotlin reflection edge")
}
