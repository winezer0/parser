package cpp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestCppNominalIdentity requires namespace class evidence and preserves signature decorations.
func TestCppNominalIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, source, identity string
		proven                 bool
	}{
		{"class pointer", "namespace n { class T; class A { virtual T* f(const T*) const override; }; }", `["const n::T *","const","n::T *"]`, true},
		{"source without header AST", "namespace n { T* A::f(const T* value) const { return nullptr; } }", `["const n::T *","const","n::T *"]`, false},
		{"alias", "namespace n { using T=int; class A { T* f(T*); }; }", "", false},
		{"typedef", "namespace n { typedef int T; class A { T* f(T*); }; }", "", false},
		{"nested shadow", "namespace n { class T; class A { class T; bool f(T*); }; }", "", false},
		{"using directive", "using namespace other; namespace n { class T; class A { T* f(T*); }; }", "", false},
		{"conditional type", "namespace n {\n#ifdef FLAG\nclass T;\n#endif\nclass A { T* f(T*); }; }", "", false},
		{"macro type", "#define T int\nnamespace n { class A { T* f(T*); }; }", "", false},
		{"qualified type deferred", "namespace n { class T; class A { bool f(n::T*); }; }", "", false},
		{"reference return", "namespace n { class T; class A { T& f(T&&); }; }", `["n::T \u0026 \u0026","","n::T \u0026"]`, true},
		{"unknown base", "namespace n { class T; class A: public External { bool f(T*); }; }", "", false},
		{"known base", "namespace n { class T; class Base {}; class A: public Base { bool f(T*); }; }", `["n::T *","","bool"]`, true},
		{"anonymous type", "namespace n { namespace { class T; } class A { bool f(T*); }; }", "", false},
		{"template shadow", "namespace n { class T; template<class T> class A { bool f(T*); }; }", "", false},
		{"pointer cv", "namespace n { class T; class A { const T* const* f(T* const*); }; }", `["n::T * const *","","const n::T * const *"]`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewCppExtractor().Extract("identity.cpp", []byte(tc.source), nil)
			require.NoError(t, err)
			defer result.Tree.Close()
			var methods []*basetypes.Node
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "f" {
					methods = append(methods, node)
				}
			}
			require.Len(t, methods, 1)
			identity, _ := methods[0].Meta[basetypes.MetaCPPCallableIdentity].(string)
			require.Equal(t, tc.identity, identity)
			proven, _ := methods[0].Meta[basetypes.MetaCPPNominalTypesProven].(bool)
			require.Equal(t, tc.proven, proven)
		})
	}
}

// TestCppIdentityRejectsFunctionPointerReturn checks unsupported syntax independently of node emission.
func TestCppIdentityRejectsFunctionPointerReturn(t *testing.T) {
	node, source := cppContractSyntax(t, "class A { int (*f())(int); };", "field_declaration")
	function, result := cppIdentityReturn(node, source)
	require.Nil(t, function)
	require.Empty(t, result)
}
