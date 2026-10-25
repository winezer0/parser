package cpp

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
)

// TestExportMacroClassMembers keeps exact class ownership and source coordinates.
func TestExportMacroClassMembers(t *testing.T) {
	for _, definition := range []string{"", `__declspec(dllexport)`, `__declspec(dllimport)`, `__attribute__((visibility("default")))`} {
		t.Run(definition, func(t *testing.T) {
			src := strings.TrimSpace("#define PUBLIC_API "+definition) + "\nnamespace demo {\nclass PUBLIC_API Service {\npublic:\n int Run(int value) { return value; }\n};\n}\n"
			result, err := NewCppExtractor().Extract("export.hpp", []byte(src), nil)
			require.NoError(t, err)
			defer result.Tree.Close()
			var got *basetypes.Node
			for _, node := range result.Nodes {
				if node.Name == "Run" && node.Kind == basetypes.KindMethod {
					got = node
				}
			}
			require.NotNil(t, got)
			require.Equal(t, "demo::Service", got.TypeName)
			require.Equal(t, 5, got.StartLine)
			require.Equal(t, 6, got.StartCol)
			require.Equal(t, src, string(result.Tree.Source()))
		})
	}
}

// TestExportMacroSafety refuses unknown, semantic, redefined and undefined macros.
func TestExportMacroSafety(t *testing.T) {
	handler := NewCppHandler()
	t.Cleanup(func() { require.NoError(t, handler.Close()) })
	for _, source := range []string{
		"class UNKNOWN Service {};",
		"#define API Other\nclass API Service {};",
		"#define API\n#define API Other\nclass API Service {};",
		"#define API\n#undef API\nclass API Service {};",
		"#define API(x)\nclass API Service {};",
		"class API Service {};\n#define API\n",
		"#define API \\n Other\nclass API Service {};",
		"#define API \nnamespace demo { class API Service {}; }",
	} {
		t.Run(source, func(t *testing.T) {
			root := parseCppRoot(t, []byte(source))
			require.Nil(t, handler.NormalizeSyntax(root, []byte(source)))
		})
	}
	source := "#define API\n// API\nconst char* text = \"API\";\nclass API Service {};"
	root := parseCppRoot(t, []byte(source))
	normalized := handler.NormalizeSyntax(root, []byte(source))
	require.Equal(t, strings.Replace(source, "class API", "class    ", 1), string(normalized))
	for _, guarded := range []string{
		"#define API\n#ifdef API\nclass API Service {};\n#endif\n",
		"#define API\n#if defined(API)\nclass API Service {};\n#endif\n",
		"#define API\n#include API\nclass API Service {};\n",
	} {
		root := parseCppRoot(t, []byte(guarded))
		require.Equal(t, strings.Replace(guarded, "class API", "class    ", 1), string(handler.NormalizeSyntax(root, []byte(guarded))))
	}
}

// parseCppRoot owns the native tree for one isolated syntax assertion.
func parseCppRoot(t *testing.T, source []byte) *tsitter.Node {
	t.Helper()
	handler := NewCppHandler()
	t.Cleanup(func() { require.NoError(t, handler.Close()) })
	tree, err := prequery.ParseFile(source, handler.Grammar())
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	return tree.RootNode()
}
