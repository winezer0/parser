package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppTemplateDeclaratorNames preserves pointer, pack, and template-template parameter identities.
func TestCppTemplateDeclaratorNames(t *testing.T) {
	for _, tc := range []struct{ parameters, name string }{
		{"int *Ptr", "Ptr"}, {"int &Ref", "Ref"}, {"typename... Types", "Types"},
		{"template<class> class Container", "Container"}, {"class = int", ""},
		{"int Count = 4", "Count"}, {"typename Value = int", "Value"},
	} {
		t.Run(tc.parameters, func(t *testing.T) {
			result, err := NewCppExtractor().Extract("template.cpp", []byte("template<"+tc.parameters+"> struct Holder {};"), nil)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindGenericParam {
					continue
				}
				count++
				if node.Name != tc.name {
					t.Errorf("parameter=%q want %q", node.Name, tc.name)
				}
			}
			want := 1
			if tc.name == "" {
				want = 0
			}
			if count != want {
				t.Fatalf("generic params=%d want=%d", count, want)
			}
		})
	}
}
