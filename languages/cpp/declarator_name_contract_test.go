package cpp

import "testing"

// TestCppQualifiedDefinitionShape separates callable names and receiver scopes through decorated declarators.
func TestCppQualifiedDefinitionShape(t *testing.T) {
	for _, tc := range []struct{ source, name, receiver string }{
		{"int* Box::get(){return nullptr;}", "get", "Box"},
		{"int& Box::get(){return field;}", "get", "Box"},
		{"int plain(){return 0;}", "plain", ""},
	} {
		t.Run(tc.source, func(t *testing.T) {
			node, src := cppContractSyntax(t, tc.source, "function_definition")
			if got := extractFuncName(node, src); got != tc.name {
				t.Errorf("name=%q want %q", got, tc.name)
			}
			if got := cppQualifiedReceiverName(node, src); got != tc.receiver {
				t.Errorf("receiver=%q want %q", got, tc.receiver)
			}
		})
	}
}

// TestCppCompositeTypeNames retains nested type references without interpreting primitive tokens as names.
func TestCppCompositeTypeNames(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   []string
	}{
		{"Pair<Item, Other> values[2];", []string{"Pair", "Item", "Other"}},
		{"space::Item values[2];", []string{"space::Item"}},
		{"int values[2];", nil},
	} {
		t.Run(tc.source, func(t *testing.T) {
			node, src := cppContractSyntax(t, tc.source, "declaration")
			got := cppCompositeTypeNames(node.ChildByFieldName("type"), src)
			if len(got) != len(tc.want) {
				t.Fatalf("names=%v want=%v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("name[%d]=%s want=%s", i, got[i], tc.want[i])
				}
			}
		})
	}
}
