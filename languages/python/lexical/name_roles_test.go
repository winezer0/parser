package lexical_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/python"
)

// TestDirectiveNameRoles distinguishes symbol uses from labels and nested code blocks.
func TestDirectiveNameRoles(t *testing.T) {
	cases := []struct {
		name, body string
		complete   bool
	}{
		{"attribute", "obj.len()", true},
		{"keyword", "invoke(len=value)", true},
		{"string", "print('len')", true},
		{"nested body", "def nested():\n        return len('1')", true},
		{"nested parameter", "def nested(len):\n        return len", true},
		{"read", "len('1')", false},
		{"object read", "len.value()", false},
		{"keyword value", "invoke(value=len)", false},
		{"assignment", "len=value", false},
		{"delete", "del len", false},
		{"default read", "def nested(value=len('1')):\n        pass", false},
		{"base read", "class Nested(len):\n        pass", false},
		{"decorator read", "@len\n    def nested():\n        pass", false},
		{"comprehension iterable", "[item for item in len]", false},
		{"comprehension walrus", "[(len := item) for item in values]", false},
		{"pattern keyword", "match value:\n        case C(len=other):\n            pass", true},
		{"import source", "from len import other", true},
		{"aliased source", "import len as other", true},
		{"import binding", "import len", false},
	}
	for _, directive := range []string{"global", "nonlocal"} {
		for _, tc := range cases {
			t.Run(directive+"/"+tc.name, func(t *testing.T) {
				source := "def f():\n    " + tc.body + "\n    " + directive + " len\n    len('1')\n"
				if directive == "nonlocal" {
					source = "def outer():\n    len=value\n" + indentSource(source)
				}
				result, err := python.NewPythonExtractor().Extract("roles.py", []byte(source), nil)
				require.NoError(t, err)
				require.Equal(t, tc.complete, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
				at := strings.LastIndex(source, "len('1')")
				prefix := source[:at]
				got := result.LexicalIndex.Lookup("len", basetypes.LexicalPosition{Line: strings.Count(prefix, "\n") + 1, Column: len(prefix) - strings.LastIndex(prefix, "\n")})
				if !tc.complete {
					require.Equal(t, []string{"Python directive follows a name use"}, result.LexicalSnapshot.Diagnostics)
					require.Equal(t, basetypes.LexicalLookup{State: basetypes.LexicalUnknown}, got)
					return
				}
				require.Empty(t, result.LexicalSnapshot.Diagnostics)
				if directive == "global" {
					require.Equal(t, basetypes.LexicalLookup{State: basetypes.LexicalAbsent}, got)
				} else {
					require.Equal(t, basetypes.LexicalUnknown, got.State)
					require.Equal(t, basetypes.LexicalVariable, got.Binding.Kind)
					require.Equal(t, basetypes.LexicalPosition{Line: 2, Column: 5}, got.Binding.Declaration)
					require.True(t, got.Deferred)
					require.False(t, got.Dynamic)
				}
			})
		}
	}
}

// indentSource nests one inline source block without changing its semantic oracle.
func indentSource(source string) string {
	result := "    "
	for _, ch := range source {
		result += string(ch)
		if ch == '\n' {
			result += "    "
		}
	}
	return result + "\n"
}
