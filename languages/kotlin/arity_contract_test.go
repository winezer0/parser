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

// TestKotlinCallArityUsesArguments preserves call-site counts independently of declarations.
func TestKotlinCallArityUsesArguments(t *testing.T) {
	for _, tc := range []struct{ name, expression, want string }{
		{"empty", "external()", "0"},
		{"arguments", "external(1, 2)", "2"},
		{"named arguments", "external(first = 1, second = 2)", "2"},
		{"trailing lambda", "external { 1 }", "1"},
		{"parentheses and lambda", "external(1) { 2 }", "2"},
		{"explicit lambda", "external({ 1 })", "1"},
		{"spread", "external(*items)", ""},
		{"optional declaration", "optional()", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "fun optional(value: Int = 1) {}\nfun caller() { " + tc.expression + " }"
			result, err := NewKotlinExtractor().Extract("call_arity.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Line != 2 {
					continue
				}
				got := ""
				if edge.ArgCount != nil {
					got = edge.ArgCount.String()
				}
				if got != tc.want {
					t.Fatalf("call arity = %q, want %q", got, tc.want)
				}
				return
			}
			t.Fatal("missing call edge")
		})
	}
	if kotlinCallArity(nil) != nil {
		t.Fatal("nil call must have unknown arity")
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
