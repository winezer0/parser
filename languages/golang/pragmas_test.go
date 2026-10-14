package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoPragmasPreserveAdjacentDirectiveOrder verifies compiler directives remain attached in source order.
func TestGoPragmasPreserveAdjacentDirectiveOrder(t *testing.T) {
	const source = `package sample

//go:noinline
// explanatory comment
//go:nosplit
func worker() {}

//go:build ignored

func detached() {}`
	result, err := NewGoExtractor().Extract("pragmas.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	pragmas := map[string][]string{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction {
			continue
		}
		if values, ok := node.Meta[basetypes.MetaPragmas].([]string); ok {
			pragmas[node.Name] = values
		}
	}
	if !reflect.DeepEqual(pragmas["worker"], []string{"noinline", "nosplit"}) {
		t.Fatalf("worker pragmas=%v", pragmas["worker"])
	}
	if _, exists := pragmas["detached"]; exists {
		t.Fatalf("detached function inherited pragmas: %v", pragmas["detached"])
	}
}
