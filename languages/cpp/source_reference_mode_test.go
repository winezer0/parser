package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestReferenceParameterModes preserves declaration permissions without reading nested callback parameters.
func TestReferenceParameterModes(t *testing.T) {
	result, err := NewCppExtractor().Extract("modes.cpp", []byte("void f(const T& read,T& both,T* pointer,T plain,void (*callback)(T& nested)){}"), nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{"read": basetypes.ReferenceReadOnly, "both": basetypes.ReferenceReadWrite, "pointer": basetypes.ReferencePointer, "plain": "", "callback": basetypes.ReferencePointer}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindParam {
			continue
		}
		want, ok := expected[node.Name]
		if !ok {
			t.Fatalf("unexpected parameter %s", node.Name)
		}
		got, _ := node.Meta[basetypes.MetaReferenceMode].(string)
		if got != want {
			t.Fatalf("parameter %s mode=%q want %q", node.Name, got, want)
		}
		delete(expected, node.Name)
	}
	if len(expected) != 0 {
		t.Fatalf("missing parameters: %v", expected)
	}
}
