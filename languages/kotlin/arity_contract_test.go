package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinOptionalAndVarargArity keeps call matching ranges conservative.
func TestKotlinOptionalAndVarargArity(t *testing.T) {
	const source = `fun optional(required: Int, optional: Int = 1) {}
fun variadic(required: Int, vararg rest: String) {}`
	result, err := NewKotlinExtractor().Extract("arity.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"optional": "1..2", "variadic": "1..*"}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindFunction {
			continue
		}
		if expected, ok := want[node.Name]; ok {
			if node.ArgCount == nil || node.ArgCount.String() != expected {
				t.Errorf("%s arity=%v, want %s", node.Name, node.ArgCount, expected)
			}
			delete(want, node.Name)
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing function arity facts: %#v", want)
	}
}

// TestKotlinGenericParameterListDoesNotSplitTypeArguments checks signature metadata.
func TestKotlinGenericParameterListDoesNotSplitTypeArguments(t *testing.T) {
	const source = `fun consume(items: Map<String, Int>, flag: Boolean = true) {}`
	result, err := NewKotlinExtractor().Extract("generic_params.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindFunction || node.Name != "consume" {
			continue
		}
		params, _ := node.Meta[basetypes.MetaParams].([]string)
		if len(params) != 2 || params[0] != "items" || params[1] != "flag" {
			t.Fatalf("signature params = %#v", params)
		}
		return
	}
	t.Fatal("missing consume function")
}

// TestKotlinFunctionTypeParameterKeepsReturnAnnotation checks nested parentheses.
func TestKotlinFunctionTypeParameterKeepsReturnAnnotation(t *testing.T) {
	const source = `fun wrap(f: (Int) -> String): (Int) -> String = f`
	result, err := NewKotlinExtractor().Extract("function_type.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindFunction && node.Name == "wrap" {
			if got := node.Meta[basetypes.MetaReturnType]; got != "(Int) -> String" {
				t.Fatalf("function return type = %#v", got)
			}
			return
		}
	}
	t.Fatal("missing wrap function")
}
