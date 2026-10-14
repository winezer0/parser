package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppReferenceMethodAndFunctionPointerFieldStayDistinct checks declarators.
func TestCppReferenceMethodAndFunctionPointerFieldStayDistinct(t *testing.T) {
	const source = `class Box {};
class Factory {
public:
    Box& make();
    int (*callback)(int);
};`
	result, err := NewCppExtractor().Extract("reference_method.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	methods, fields := map[string]bool{}, map[string]bool{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindMethod {
			methods[node.Name] = true
		}
		if node.Kind == basetypes.KindField {
			fields[node.Name] = true
		}
	}
	if !methods["make"] || fields["make"] || !fields["callback"] || methods["callback"] {
		t.Fatalf("methods=%v fields=%v", methods, fields)
	}
}
