package lexical_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/python"
	pylexical "github.com/winezer0/parser/languages/python/lexical"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestPythonBindingStates checks language semantics independently of emitted graph ownership.
func TestPythonBindingStates(t *testing.T) {
	for _, tc := range []struct{ name, source, state, kind string }{
		{"tuple assignment", "def f():\n    len, other = values\n    len([]) # probe\n", "bound", "variable"},
		{"typed default", "def f(len: object = value):\n    len([]) # probe\n", "bound", "parameter"},
		{"typed variadic", "def f(*len: object, **kwargs: object):\n    len([]) # probe\n", "bound", "parameter"},
		{"with alias", "def f():\n    with manager() as len:\n        len([]) # probe\n", "bound", "variable"},
		{"loop body", "def f():\n    for len in values:\n        len([]) # probe\n    else:\n        pass\n", "bound", "variable"},
		{"loop exit", "def f():\n    for len in values:\n        pass\n    len([]) # probe\n", "unknown", "variable"},
		{"while exit", "def f():\n    while flag:\n        len = 0\n    len([]) # probe\n", "unknown", "variable"},
		{"walrus", "def f():\n    (len := 0)\n    len([]) # probe\n", "bound", "variable"},
		{"comprehension walrus", "def f():\n    values = [(len := 0) for item in source]\n    len([]) # probe\n", "unknown", "variable"},
		{"nested comprehension walrus", "def f():\n    values = [[(len := 0) for y in ys] for x in xs]\n    len([]) # probe\n", "unknown", "variable"},
		{"class pattern", "def f(value):\n    match value:\n        case Point(len, other=alias):\n            pass\n    len([]) # probe\n", "unknown", "variable"},
		{"keyword capture", "def f(value):\n    match value:\n        case Point(other=len):\n            pass\n    len([]) # probe\n", "unknown", "variable"},
		{"keyword label", "def f(value):\n    match value:\n        case Point(len=other):\n            pass\n    len([]) # probe\n", "absent", ""},
		{"keyword qualified value", "def f(value):\n    match value:\n        case Point(other=Constants.len):\n            pass\n    len([]) # probe\n", "absent", ""},
		{"dict pattern", "def f(value):\n    match value:\n        case {'key': len, **rest}:\n            pass\n    len([]) # probe\n", "unknown", "variable"},
		{"qualified value pattern", "def f(value):\n    match value:\n        case Constants.len:\n            pass\n    len([]) # probe\n", "absent", ""},
		{"attribute excluded", "def f():\n    obj.len = 0\n    obj['len'] = 0\n    len([]) # probe\n", "absent", ""},
		{"wildcard import", "from extension import *\nlen([]) # probe\n", "unknown", ""},
		{"builtins mutation", "import builtins as b\nb.len = 0\nlen([]) # probe\n", "unknown", ""},
		{"builtins deletion", "import builtins\ndel builtins.len\nlen([]) # probe\n", "unknown", ""},
		{"locals mutation", "locals()['len'] = 0\nlen([]) # probe\n", "unknown", ""},
		{"global import", "def f():\n    global len\n    from builtins import len\n    len([]) # probe\n", "unknown", "import"},
		{"nonlocal import", "def outer():\n    len = 0\n    class C:\n        def f():\n            nonlocal len\n            from builtins import len\n            len([]) # probe\n", "unknown", "variable"},
		{"function before directive", "def f():\n    global len\n    def len(value): return value\n    len([]) # probe\n", "unknown", "function"},
		{"type alias", "type len[T] = list[T]\nlen([]) # probe\n", "unknown", "type"},
		{"builtin", "def f():\n    len([]) # probe\n", "absent", ""},
		{"parameter", "def f(len):\n    len([]) # probe\n", "bound", "parameter"},
		{"future local", "def f():\n    len([]) # probe\n    len = 0\n", "uninitialized", "variable"},
		{"initialized", "def f():\n    len = 0\n    len([]) # probe\n", "bound", "variable"},
		{"conditional", "def f(flag):\n    if flag:\n        len = 0\n    len([]) # probe\n", "unknown", "variable"},
		{"deleted local", "def f():\n    len = 0\n    del len\n    len([]) # probe\n", "uninitialized", "variable"},
		{"deleted module", "len = 0\ndel len\nlen([]) # probe\n", "absent", ""},
		{"module future", "len([]) # probe\nlen = 0\n", "absent", ""},
		{"delayed outer", "def f():\n    len([]) # probe\nlen = 0\n", "unknown", "variable"},
		{"global read", "def f():\n    global len\n    len([]) # probe\n", "absent", ""},
		{"global write", "def f():\n    global len\n    len = 0\n    len([]) # probe\n", "unknown", "variable"},
		{"nonlocal", "def outer():\n    len = 0\n    def f():\n        nonlocal len\n        len([]) # probe\n", "unknown", "variable"},
		{"class fallback", "class C:\n    len([]) # probe\n    len = 0\n", "absent", ""},
		{"class method", "class C:\n    len = 0\n    def f(self):\n        len([]) # probe\n", "absent", ""},
		{"default outer", "def f(len=len([])): # probe\n    pass\n", "absent", ""},
		{"lambda default", "f = lambda len=len([]): 0 # probe\n", "absent", ""},
		{"comprehension body", "x = [len([]) for len in values] # probe\n", "bound", "variable"},
		{"first iterable", "x = [len for len in len([])] # probe\n", "absent", ""},
		{"later iterable", "x = [value for value in values for len in len([])] # probe\n", "uninitialized", "variable"},
		{"generator first iterable", "x = (len for len in len([])) # probe\n", "absent", ""},
		{"exception cleanup", "def f():\n    try:\n        run()\n    except Exception as len:\n        pass\n    len([]) # probe\n", "unknown", "variable"},
		{"pattern capture", "def f(value):\n    match value:\n        case [len]:\n            pass\n    len([]) # probe\n", "unknown", "variable"},
		{"exec", "def f():\n    exec(code)\n    len([]) # probe\n", "unknown", ""},
		{"namespace mutation", "globals()['len'] = 0\nlen([]) # probe\n", "unknown", ""},
		{"annotation only", "def f():\n    len: int\n    len([]) # probe\n", "uninitialized", "variable"},
		{"stable source", "def len(value):\n    return value\ndef f():\n    len([]) # probe\n", "bound", "function"},
		{"stable import", "from builtins import len\ndef f():\n    len([]) # probe\n", "bound", "import"},
		{"import overwrite", "len = 0\nfrom builtins import len\nlen([]) # probe\n", "bound", "import"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := python.NewPythonExtractor().Extract("source.py", []byte(tc.source), nil)
			require.NoError(t, err)
			require.NotNil(t, result.LexicalSnapshot)
			require.True(t, result.LexicalSnapshot.Complete, "%v", result.LexicalSnapshot.Diagnostics)
			for row, line := range strings.Split(tc.source, "\n") {
				if !strings.Contains(line, "# probe") {
					continue
				}
				at := basetypes.LexicalPosition{Line: row + 1, Column: strings.Index(line, "len(") + 1}
				got := result.LexicalIndex.Lookup("len", at)
				require.Equal(t, tc.state, got.State, "facts=%+v", result.LexicalSnapshot)
				if tc.kind != "" {
					require.Equal(t, tc.kind, got.Binding.Kind)
				}
			}
		})
	}
}

// TestPythonInvalidDirectivesPreserveUnknown rejects invalid compiler-level classifications.
func TestPythonInvalidDirectivesPreserveUnknown(t *testing.T) {
	for _, source := range []string{
		"nonlocal len\n", "def f():\n    nonlocal len\n", "def f(len):\n    global len\n",
		"def f():\n    len([])\n    global len\n", "def f():\n    len = 0\n    global len\n",
		"def f():\n    global len\n    nonlocal len\n",
	} {
		t.Run(source, func(t *testing.T) {
			result, err := python.NewPythonExtractor().Extract("source.py", []byte(source), nil)
			require.NoError(t, err)
			require.False(t, result.LexicalSnapshot.Complete)
			require.NotEmpty(t, result.LexicalSnapshot.Diagnostics)
		})
	}
	for _, source := range [][]byte{nil, []byte("def broken(:\n")} {
		facts := pylexical.Build(nil, source, nil)
		require.False(t, facts.Complete)
		index, err := shared.New(facts)
		require.NoError(t, err)
		require.Equal(t, basetypes.LexicalUnknown, index.Lookup("len", basetypes.LexicalPosition{Line: 1, Column: 1}).State)
	}
}
