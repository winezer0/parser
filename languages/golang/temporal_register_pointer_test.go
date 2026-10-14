package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoTemporalRegisterPointerFunctionPreservesName verifies pointer function registrations retain the function name.
func TestGoTemporalRegisterPointerFunctionPreservesName(t *testing.T) {
	const source = `package sample
func Activity() {}
func register(worker interface{ RegisterActivity(interface{}) }) {
	worker.RegisterActivity(&Activity)
}`
	result, err := NewGoExtractor().Extract("temporal-register-pointer.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaTemporalKind] != "activity" {
			continue
		}
		if edge.Meta[basetypes.MetaTemporalName] != "Activity" || len(edge.Vias) != 1 || edge.Vias[0] != basetypes.ViaTemporalRegister {
			t.Fatalf("Temporal pointer registration=%v, vias=%v", edge.Meta, edge.Vias)
		}
		return
	}
	t.Fatal("missing Temporal pointer registration")
}
