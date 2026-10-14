package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppConstrainedTemplateKeepsParameterKinds checks value, default, and concept parameters.
func TestCppConstrainedTemplateKeepsParameterKinds(t *testing.T) {
	const source = `template<int N, class T = int, std::integral U> struct Box {};`
	result, err := NewCppExtractor().Extract("concept.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	// The grammar does not distinguish a qualified concept from a qualified value type.
	want := map[string]string{"N": "", "T": "", "U": ""}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindGenericParam {
			continue
		}
		bound, _ := node.Meta[basetypes.MetaBound].(string)
		if expected, ok := want[node.Name]; ok {
			if bound != expected {
				t.Fatalf("parameter %s bound=%q, want %q", node.Name, bound, expected)
			}
			delete(want, node.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing template parameters=%v", want)
	}
}
