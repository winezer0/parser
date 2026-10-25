package cpp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestCppCallableIdentity preserves supported redeclarations and refuses ambiguous type lookup.
func TestCppCallableIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		eligible     bool
	}{
		{"defaults", "class A { public: void f(const char* p, int n=0); }; void A::f(const char* value, int count) {}", true},
		{"const member", "class A { public: int f(int n) const; }; int A::f(int v) const { return v; }", true},
		{"alias", "using Count=int; class A { void f(Count n); };", false},
		{"template", "template<class T> class A { void f(int n); };", false},
		{"pointer return", "class A { int* f(int n); }; int* A::f(int n) { return nullptr; }", true},
		{"anonymous namespace", "namespace { class A { void f(int n); }; }", false},
		{"function pointer", "class A { void f(void (*p)(int)); };", false},
		{"include guard", "#ifndef API_INCLUDED\n#define API_INCLUDED\nclass A { public: void f(int n=0); };\n#endif\nvoid A::f(int n) {}", true},
		{"conditional", "#ifdef ENABLE_API\nclass A { void f(int n); };\n#endif", false},
		{"qualified return", "class A { const int f(int n); }; const int A::f(int n) { return n; }", true},
		{"variadic", "class A { void f(int n, ...); };", false},
		{"array", "class A { void f(int n[]); };", false},
		{"noexcept", "class A { void f(int n) noexcept; };", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCppExtractor().Extract("identity.cpp", []byte(tc.source), nil)
			require.NoError(t, err)
			defer result.Tree.Close()
			var shapes []string
			var bodies []bool
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindMethod || node.Name != "f" {
					continue
				}
				shape, _ := node.Meta[basetypes.MetaCPPCallableIdentity].(string)
				require.Equal(t, tc.eligible, shape != "")
				shapes = append(shapes, shape)
				body, exists := node.Meta[basetypes.MetaCPPDefinition].(bool)
				require.True(t, exists)
				bodies = append(bodies, body)
			}
			require.NotEmpty(t, shapes)
			if tc.eligible {
				require.Len(t, shapes, 2)
				require.Equal(t, shapes[0], shapes[1])
				require.ElementsMatch(t, []bool{false, true}, bodies)
			}
		})
	}
	require.NotEqual(t, cppIdentityTokens("const int*"), cppIdentityTokens("int*"))
	require.NotEqual(t, cppIdentityTokens("int&"), cppIdentityTokens("int&&"))
}
