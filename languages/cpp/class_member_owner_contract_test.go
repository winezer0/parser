package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppNestedClassMembersKeepOwner rejects members leaking into the enclosing class.
func TestCppNestedClassMembersKeepOwner(t *testing.T) {
	const source = `class Outer { public:
 class Inner { public: int value; Inner() {} ~Inner() {} void run() {} };
};`
	result, err := NewCppExtractor().Extract("nested.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindMethod && node.Kind != basetypes.KindField {
			continue
		}
		if node.TypeName != "Outer::Inner" {
			t.Errorf("member %s has wrong owner %q", node.Name, node.TypeName)
		}
		seen[node.Name]++
	}
	for _, name := range []string{"value", "Inner", "~Inner", "run"} {
		if seen[name] != 1 {
			t.Errorf("member %q count=%d, all=%v", name, seen[name], seen)
		}
	}
}
