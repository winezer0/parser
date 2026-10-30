package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinVarargBindingRoles preserves the vararg collection and subsequent named-only formals.
func TestKotlinVarargBindingRoles(t *testing.T) {
	const source = "fun target(first: String, vararg values: String, tail: String) {}\n"
	result, err := NewKotlinExtractor().Extract("parameters.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindParam {
			continue
		}
		got[node.Name], _ = node.Meta[basetypes.MetaParameterKind].(string)
		if node.Name == "values" && node.Meta[basetypes.MetaVariadic] != true {
			t.Fatal("vararg declaration lost its collection slot")
		}
	}
	for name, want := range map[string]string{"first": basetypes.ParameterPositionalOrKeyword, "values": basetypes.ParameterPositionalOrKeyword, "tail": basetypes.ParameterKeywordOnly} {
		if got[name] != want {
			t.Errorf("%s binding kind=%q want=%q", name, got[name], want)
		}
	}
}
