package declarations_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	java "github.com/winezer0/parser/languages/java"
)

// TestJavaSignatureVarargsAndGenericBounds checks parameter and bound evidence.
func TestJavaSignatureVarargsAndGenericBounds(t *testing.T) {
	src := []byte(`import java.util.List;
class Service {
 <T extends Comparable<T> & java.io.Serializable> List<T> apply(String... names, List<? extends Number> values) {
  return null;
 }
}`)
	result, err := java.NewJavaExtractor().Extract("Service.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantParams := map[string]int{"names": 1, "values": 2}
	bound := false
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindParam {
			position, ok := wantParams[node.Name]
			if !ok {
				continue
			}
			if node.Meta[basetypes.MetaPosition] != position {
				t.Errorf("%s position=%v", node.Name, node.Meta[basetypes.MetaPosition])
			}
			if node.Name == "names" && node.Meta[basetypes.MetaVariadic] != true {
				t.Errorf("varargs flag=%v", node.Meta[basetypes.MetaVariadic])
			}
			delete(wantParams, node.Name)
		}
		if node.Kind == basetypes.KindGenericParam && node.Name == "T" {
			if node.Meta[basetypes.MetaBound] != "Comparable<T> & java.io.Serializable" {
				t.Errorf("bound=%v", node.Meta[basetypes.MetaBound])
			}
			bound = true
		}
	}
	if len(wantParams) != 0 || !bound {
		t.Errorf("missing signature facts: params=%v bound=%v", wantParams, bound)
	}
}

// TestJavaTrailingParameterDimensionsPreserveType checks Java's name-suffix array form.
func TestJavaTrailingParameterDimensionsPreserveType(t *testing.T) {
	src := []byte(`class Use { void accept(String names[], int flags[][]) {} }`)
	result, err := java.NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"names": "String[]", "flags": "int[][]"}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindParam {
			continue
		}
		if expected, ok := want[node.Name]; ok {
			if node.Meta[basetypes.MetaType] != expected {
				t.Errorf("%s type=%v, want %s", node.Name, node.Meta[basetypes.MetaType], expected)
			}
			delete(want, node.Name)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing parameters: %v", want)
	}
}

// TestJavaTrailingReturnDimensionsPreserveType checks array dimensions after the method parameters.
func TestJavaTrailingReturnDimensionsPreserveType(t *testing.T) {
	src := []byte(`class Use { String names()[] { return null; } int flags()[][] { return null; } }
interface Api { long values()[]; }`)
	result, err := java.NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"names": "String[]", "flags": "int[][]", "values": "long[]"}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindMethod {
			continue
		}
		expected, ok := want[node.Name]
		if !ok {
			continue
		}
		if node.Meta[basetypes.MetaReturnType] != expected {
			t.Errorf("%s return type=%v, want %s", node.Name, node.Meta[basetypes.MetaReturnType], expected)
		}
		slots, _ := node.Meta[basetypes.MetaTypeSlots].([]basetypes.TypeSlotFact)
		if len(slots) != 1 || slots[0].Role != basetypes.TypeCandidateReturn || slots[0].Raw != expected {
			t.Errorf("%s return slots=%v, want %s", node.Name, slots, expected)
		}
		delete(want, node.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing methods: %v", want)
	}
}
