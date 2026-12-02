package python

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
)

// TestPythonLookupRequiresBuiltinBinding distinguishes callable factories from proven builtin lookups.
func TestPythonLookupRequiresBuiltinBinding(t *testing.T) {
	for _, test := range []struct {
		name, source string
		reflection   bool
	}{
		{"builtin", "def invoke(obj):\n    getattr(obj, 'run')()\n", true},
		{"builtin default", "def invoke(obj, fallback):\n    getattr(obj, 'run', fallback)()\n", true},
		{"builtin module alias", "import builtins as bi\ndef invoke(obj):\n    bi.getattr(obj, 'run')()\n", true},
		{"module alias rebound", "import builtins as bi\nbi = custom\ndef invoke(obj):\n    bi.getattr(obj, 'run')()\n", false},
		{"module attribute mutation", "import builtins as bi\nbi.getattr = custom\ndef invoke(obj):\n    bi.getattr(obj, 'run')()\n", false},
		{"keyword lookup", "def invoke(obj):\n    getattr(obj, name='run')()\n", false},
		{"expanded lookup", "def invoke(args):\n    getattr(*args)()\n", false},
		{"missing key", "def invoke(obj):\n    getattr(obj)()\n", false},
		{"too many arguments", "def invoke(obj, a, b):\n    getattr(obj, 'run', a, b)()\n", false},
		{"parameter", "def invoke(getattr, obj):\n    getattr(obj, 'run')()\n", false},
		{"other factory", "def factory(obj, key): return obj\ndef invoke(obj):\n    factory(obj, 'run')()\n", false},
		{"source function", "def getattr(obj, key): return obj\ndef invoke(obj):\n    getattr(obj, 'run')()\n", false},
		{"builtin import alias", "from builtins import getattr as lookup\ndef invoke(obj):\n    lookup(obj, 'run')()\n", true},
		{"rebound import alias", "from builtins import getattr as lookup\nlookup = custom\ndef invoke(obj):\n    lookup(obj, 'run')()\n", false},
		{"other import", "from custom import getattr\ndef invoke(obj):\n    getattr(obj, 'run')()\n", false},
		{"local alias", "def invoke(obj, custom):\n    getattr = custom\n    getattr(obj, 'run')()\n", false},
		{"conditional rebind", "if flag:\n    getattr = custom\ndef invoke(obj):\n    getattr(obj, 'run')()\n", false},
		{"builtin mutation", "import builtins\nbuiltins.getattr = custom\ndef invoke(obj):\n    getattr(obj, 'run')()\n", false},
		{"global mutation", "globals()['getattr'] = custom\ndef invoke(obj):\n    getattr(obj, 'run')()\n", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			extractor := NewPythonExtractor()
			t.Cleanup(func() { require.NoError(t, extractor.Close()) })
			result, err := extractor.Extract("lookup.py", []byte(test.source), nil)
			require.NoError(t, err)
			t.Cleanup(result.Tree.Release)
			require.True(t, result.LexicalSnapshot.Complete)
			reflections, opaque := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				fact := dynamicdispatch.FactFromEdge(edge)
				if fact.Mechanism == basetypes.DynamicMechanismReflection {
					reflections++
					require.Equal(t, "run", fact.Key)
					require.Equal(t, basetypes.DynamicKeyLiteral, fact.KeyKind)
				}
				if fact.Mechanism == "" && basetypes.ToNodeFromID(edge.To).Name == "*" {
					opaque++
					require.True(t, basetypes.IsUnresolvedTarget(edge.To))
					require.Equal(t, basetypes.LexicalUnknown, edge.Meta[basetypes.MetaLexicalState])
				}
			}
			if test.reflection {
				require.Equal(t, 1, reflections)
				require.Zero(t, opaque)
			} else {
				require.Zero(t, reflections)
				require.Equal(t, 1, opaque)
			}
		})
	}
}
